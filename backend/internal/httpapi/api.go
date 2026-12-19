package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"foodapp/internal/auth"
	"foodapp/internal/payments"
	"foodapp/internal/store"
)

type API struct {
	Store          *store.Store
	Stripe         *payments.Stripe
	CORSOrigin     string
	JWTSecret      []byte
	GoogleClientID string
	HTTP           *http.Client
}

type ctxKey struct{}

func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /api/restaurants", a.listRestaurants)
	mux.HandleFunc("GET /api/restaurants/{id}/menu", a.listMenu)
	mux.HandleFunc("POST /api/events", a.recordEvent)

	mux.HandleFunc("POST /api/auth/google", a.googleLogin)
	mux.Handle("GET /api/me", a.requireAuth(http.HandlerFunc(a.me)))
	mux.Handle("POST /api/orders", a.requireAuth(http.HandlerFunc(a.createOrder)))

	// Called by Stripe, authenticated by signature rather than a session.
	mux.HandleFunc("POST /api/stripe/webhook", a.stripeWebhook)
	return a.cors(mux)
}

func (a *API) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", a.CORSOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// ---- auth

func (a *API) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			fail(w, 401, "login required")
			return
		}
		uid, err := auth.Verify(a.JWTSecret, tok)
		if err != nil {
			fail(w, 401, "invalid or expired session")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, uid)))
	})
}

func userID(r *http.Request) int64 { return r.Context().Value(ctxKey{}).(int64) }

func (a *API) googleLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Credential string `json:"credential"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&in); err != nil || in.Credential == "" {
		fail(w, 400, "bad request")
		return
	}
	prof, err := auth.VerifyGoogleIDToken(r.Context(), a.HTTP, in.Credential, a.GoogleClientID)
	if err != nil {
		log.Println("google login:", err)
		fail(w, 401, "google sign-in failed")
		return
	}
	u, err := a.Store.UpsertUser(r.Context(), prof.Sub, prof.Email, prof.Name)
	if err != nil {
		log.Println(err)
		fail(w, 500, "internal error")
		return
	}
	writeJSON(w, 200, map[string]any{"token": auth.Sign(a.JWTSecret, u.ID, 7*24*time.Hour), "user": u})
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	u, err := a.Store.GetUser(r.Context(), userID(r))
	if err != nil {
		fail(w, 401, "unknown user")
		return
	}
	writeJSON(w, 200, u)
}

// ---- catalog

func (a *API) listRestaurants(w http.ResponseWriter, r *http.Request) {
	rs, err := a.Store.ListRestaurants(r.Context())
	if err != nil {
		log.Println(err)
		fail(w, 500, "internal error")
		return
	}
	writeJSON(w, 200, rs)
}

func (a *API) listMenu(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, 400, "bad id")
		return
	}
	items, err := a.Store.ListMenu(r.Context(), id)
	if err != nil {
		log.Println(err)
		fail(w, 500, "internal error")
		return
	}
	writeJSON(w, 200, items)
}

// ---- orders & payments

// createOrder stores a pending order and returns a Stripe client secret. The
// order only becomes "placed" once Stripe's webhook confirms payment.
func (a *API) createOrder(w http.ResponseWriter, r *http.Request) {
	if !a.Stripe.Enabled() {
		fail(w, 503, "payments are not configured")
		return
	}
	var in store.OrderInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
		fail(w, 400, "bad json")
		return
	}
	u, err := a.Store.GetUser(r.Context(), userID(r))
	if err != nil {
		fail(w, 401, "unknown user")
		return
	}
	o, err := a.Store.CreateOrder(r.Context(), u, in)
	if errors.Is(err, store.ErrInvalidOrder) {
		fail(w, 422, "invalid order")
		return
	} else if err != nil {
		log.Println(err)
		fail(w, 500, "internal error")
		return
	}
	piID, secret, err := a.Stripe.CreatePaymentIntent(r.Context(), o.TotalCents, o.ID)
	if err == nil {
		err = a.Store.SetPaymentIntent(r.Context(), o.ID, piID)
	}
	if err != nil {
		log.Println(err)
		fail(w, 502, "could not start payment")
		return
	}
	writeJSON(w, 201, map[string]any{"id": o.ID, "status": o.Status, "totalCents": o.TotalCents, "clientSecret": secret})
}

func (a *API) stripeWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		fail(w, 400, "bad body")
		return
	}
	if err := a.Stripe.VerifyWebhook(body, r.Header.Get("Stripe-Signature"), 5*time.Minute, time.Now()); err != nil {
		fail(w, 400, "bad signature")
		return
	}
	var ev payments.WebhookEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		fail(w, 400, "bad event")
		return
	}
	if ev.Type == "payment_intent.succeeded" {
		obj := ev.Data.Object
		orderID, err := strconv.ParseInt(obj.Metadata["order_id"], 10, 64)
		if err == nil && strings.EqualFold(obj.Currency, a.Stripe.Currency) {
			if err := a.Store.MarkOrderPaid(r.Context(), orderID, obj.ID, obj.Amount); err != nil {
				log.Println("mark paid:", err)
				fail(w, 500, "retry") // non-2xx makes Stripe retry
				return
			}
		}
	}
	w.WriteHeader(http.StatusOK)
}

// ---- analytics events

func (a *API) recordEvent(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Type    string          `json:"type"`
		Payload json.RawMessage `json:"payload"`
	}
	body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err := json.Unmarshal(body, &in); err != nil || in.Type == "" {
		fail(w, 400, "bad event")
		return
	}
	// order_placed is only ever emitted server-side after verified payment.
	if in.Type == "order_placed" {
		fail(w, 400, "reserved event type")
		return
	}
	if len(in.Payload) == 0 {
		in.Payload = json.RawMessage(`{}`)
	}
	if err := a.Store.RecordEvent(r.Context(), in.Type, in.Payload); err != nil {
		log.Println(err)
		fail(w, 500, "internal error")
		return
	}
	w.WriteHeader(http.StatusAccepted)
}
