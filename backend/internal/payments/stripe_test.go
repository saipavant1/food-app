package payments

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func header(secret, payload string, ts time.Time) string {
	t := strconv.FormatInt(ts.Unix(), 10)
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(t + "." + payload))
	return "t=" + t + ",v1=" + hex.EncodeToString(m.Sum(nil))
}

func TestVerifyWebhook(t *testing.T) {
	s := NewStripe("sk", "whsec_test", "usd")
	now := time.Now()
	body := `{"type":"payment_intent.succeeded"}`
	if err := s.VerifyWebhook([]byte(body), header("whsec_test", body, now), 5*time.Minute, now); err != nil {
		t.Fatal(err)
	}
	if err := s.VerifyWebhook([]byte(body+" "), header("whsec_test", body, now), 5*time.Minute, now); err == nil {
		t.Fatal("tampered body accepted")
	}
	if err := s.VerifyWebhook([]byte(body), header("wrong", body, now), 5*time.Minute, now); err == nil {
		t.Fatal("wrong secret accepted")
	}
	if err := s.VerifyWebhook([]byte(body), header("whsec_test", body, now.Add(-time.Hour)), 5*time.Minute, now); err == nil {
		t.Fatal("stale timestamp accepted")
	}
	if err := s.VerifyWebhook([]byte(body), "", 5*time.Minute, now); err == nil {
		t.Fatal("missing header accepted")
	}
}

func TestCreatePaymentIntent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		form := string(b)
		if r.Header.Get("Authorization") != "Bearer sk" || r.Header.Get("Idempotency-Key") != "order-7" ||
			!strings.Contains(form, "amount=1299") || !strings.Contains(form, "metadata%5Border_id%5D=7") {
			w.WriteHeader(400)
			w.Write([]byte(`{"error":{"message":"bad request: ` + form + `"}}`))
			return
		}
		w.Write([]byte(`{"id":"pi_1","client_secret":"pi_1_secret"}`))
	}))
	defer srv.Close()
	s := NewStripe("sk", "", "usd")
	s.BaseURL = srv.URL
	id, secret, err := s.CreatePaymentIntent(context.Background(), 1299, 7)
	if err != nil || id != "pi_1" || secret != "pi_1_secret" {
		t.Fatalf("%v %q %q", err, id, secret)
	}
}
