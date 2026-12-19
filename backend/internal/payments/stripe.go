// Package payments talks to Stripe's REST API directly (no SDK dependency).
package payments

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Stripe struct {
	SecretKey     string
	WebhookSecret string
	Currency      string
	BaseURL       string // overridable for tests
	HTTP          *http.Client
}

func NewStripe(secret, webhookSecret, currency string) *Stripe {
	return &Stripe{SecretKey: secret, WebhookSecret: webhookSecret, Currency: currency,
		BaseURL: "https://api.stripe.com", HTTP: &http.Client{Timeout: 20 * time.Second}}
}

func (s *Stripe) Enabled() bool { return s.SecretKey != "" }

// CreatePaymentIntent creates an intent for an order. The idempotency key makes
// retries safe (one intent per order).
func (s *Stripe) CreatePaymentIntent(ctx context.Context, amountCents int, orderID int64) (id, clientSecret string, err error) {
	form := url.Values{}
	form.Set("amount", strconv.Itoa(amountCents))
	form.Set("currency", s.Currency)
	form.Set("automatic_payment_methods[enabled]", "true")
	form.Set("metadata[order_id]", strconv.FormatInt(orderID, 10))

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.BaseURL+"/v1/payment_intents", strings.NewReader(form.Encode()))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+s.SecretKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Idempotency-Key", fmt.Sprintf("order-%d", orderID))

	resp, err := s.HTTP.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out struct {
		ID           string `json:"id"`
		ClientSecret string `json:"client_secret"`
		Error        struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &out)
	if resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("stripe: http %d: %s", resp.StatusCode, out.Error.Message)
	}
	return out.ID, out.ClientSecret, nil
}

var ErrBadSignature = errors.New("invalid stripe signature")

// VerifyWebhook validates the Stripe-Signature header (t=...,v1=...) against
// the raw request body, rejecting timestamps older than the tolerance.
func (s *Stripe) VerifyWebhook(payload []byte, sigHeader string, tolerance time.Duration, now time.Time) error {
	var ts string
	var sigs []string
	for _, part := range strings.Split(sigHeader, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch k {
		case "t":
			ts = v
		case "v1":
			sigs = append(sigs, v)
		}
	}
	t, err := strconv.ParseInt(ts, 10, 64)
	if err != nil || len(sigs) == 0 || s.WebhookSecret == "" {
		return ErrBadSignature
	}
	if d := now.Sub(time.Unix(t, 0)); d > tolerance || d < -tolerance {
		return ErrBadSignature
	}
	m := hmac.New(sha256.New, []byte(s.WebhookSecret))
	m.Write([]byte(ts + "." + string(payload)))
	expected := hex.EncodeToString(m.Sum(nil))
	for _, sig := range sigs {
		if hmac.Equal([]byte(expected), []byte(sig)) {
			return nil
		}
	}
	return ErrBadSignature
}

// WebhookEvent is the subset of a Stripe event we use.
type WebhookEvent struct {
	Type string `json:"type"`
	Data struct {
		Object struct {
			ID       string            `json:"id"`
			Amount   int               `json:"amount"`
			Currency string            `json:"currency"`
			Metadata map[string]string `json:"metadata"`
		} `json:"object"`
	} `json:"data"`
}
