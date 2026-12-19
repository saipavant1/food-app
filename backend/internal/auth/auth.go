// Package auth issues/verifies our own session JWTs (HS256) and verifies
// Google ID tokens. Standard library only.
package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var ErrInvalidToken = errors.New("invalid token")

var enc = base64.RawURLEncoding

const header = `{"alg":"HS256","typ":"JWT"}`

type claims struct {
	Sub int64 `json:"sub"`
	Exp int64 `json:"exp"`
}

func sign(secret []byte, data string) string {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte(data))
	return enc.EncodeToString(m.Sum(nil))
}

// Sign returns a signed session token for the given user id.
func Sign(secret []byte, userID int64, ttl time.Duration) string {
	payload, _ := json.Marshal(claims{Sub: userID, Exp: time.Now().Add(ttl).Unix()})
	data := enc.EncodeToString([]byte(header)) + "." + enc.EncodeToString(payload)
	return data + "." + sign(secret, data)
}

// Verify checks the signature and expiry and returns the user id.
func Verify(secret []byte, token string) (int64, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return 0, ErrInvalidToken
	}
	if !hmac.Equal([]byte(sign(secret, parts[0]+"."+parts[1])), []byte(parts[2])) {
		return 0, ErrInvalidToken
	}
	if h, err := enc.DecodeString(parts[0]); err != nil || string(h) != header {
		return 0, ErrInvalidToken
	}
	raw, err := enc.DecodeString(parts[1])
	if err != nil {
		return 0, ErrInvalidToken
	}
	var c claims
	if err := json.Unmarshal(raw, &c); err != nil || c.Sub == 0 || time.Now().Unix() >= c.Exp {
		return 0, ErrInvalidToken
	}
	return c.Sub, nil
}

type GoogleProfile struct {
	Sub   string
	Email string
	Name  string
}

// TokenInfoURL is a variable so tests can point it at a fake server.
var TokenInfoURL = "https://oauth2.googleapis.com/tokeninfo"

// VerifyGoogleIDToken validates a Google Identity Services credential via
// Google's tokeninfo endpoint and checks audience, issuer and email_verified.
func VerifyGoogleIDToken(ctx context.Context, hc *http.Client, idToken, clientID string) (*GoogleProfile, error) {
	if clientID == "" {
		return nil, errors.New("google client id not configured")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, TokenInfoURL+"?id_token="+url.QueryEscape(idToken), nil)
	if err != nil {
		return nil, err
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, ErrInvalidToken
	}
	var info struct {
		Aud           string `json:"aud"`
		Iss           string `json:"iss"`
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified string `json:"email_verified"`
		Name          string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}
	if info.Aud != clientID || info.Sub == "" ||
		(info.Iss != "accounts.google.com" && info.Iss != "https://accounts.google.com") ||
		info.EmailVerified != "true" {
		return nil, fmt.Errorf("%w: audience/issuer/email check failed", ErrInvalidToken)
	}
	return &GoogleProfile{Sub: info.Sub, Email: info.Email, Name: info.Name}, nil
}
