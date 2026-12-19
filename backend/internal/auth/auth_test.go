package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

var secret = []byte("0123456789abcdef0123456789abcdef")

func TestSignVerify(t *testing.T) {
	tok := Sign(secret, 42, time.Hour)
	if id, err := Verify(secret, tok); err != nil || id != 42 {
		t.Fatalf("got %d, %v", id, err)
	}
	if _, err := Verify([]byte("other-secret-other-secret-other!"), tok); err == nil {
		t.Fatal("wrong secret accepted")
	}
	parts := strings.Split(tok, ".")
	if _, err := Verify(secret, parts[0]+"."+parts[1]+"x."+parts[2]); err == nil {
		t.Fatal("tampered payload accepted")
	}
	if _, err := Verify(secret, Sign(secret, 42, -time.Minute)); err == nil {
		t.Fatal("expired token accepted")
	}
	if _, err := Verify(secret, "garbage"); err == nil {
		t.Fatal("garbage accepted")
	}
}

func TestGoogleVerify(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("id_token") {
		case "good":
			w.Write([]byte(`{"aud":"cid","iss":"https://accounts.google.com","sub":"s1","email":"a@b.c","email_verified":"true","name":"Ann"}`))
		case "wrongaud":
			w.Write([]byte(`{"aud":"other","iss":"accounts.google.com","sub":"s1","email":"a@b.c","email_verified":"true"}`))
		case "unverified":
			w.Write([]byte(`{"aud":"cid","iss":"accounts.google.com","sub":"s1","email":"a@b.c","email_verified":"false"}`))
		default:
			w.WriteHeader(400)
		}
	}))
	defer srv.Close()
	old := TokenInfoURL
	TokenInfoURL = srv.URL
	defer func() { TokenInfoURL = old }()

	p, err := VerifyGoogleIDToken(context.Background(), srv.Client(), "good", "cid")
	if err != nil || p.Sub != "s1" || p.Name != "Ann" {
		t.Fatalf("good: %v %+v", err, p)
	}
	for _, bad := range []string{"wrongaud", "unverified", "invalid"} {
		if _, err := VerifyGoogleIDToken(context.Background(), srv.Client(), bad, "cid"); err == nil {
			t.Fatalf("%s accepted", bad)
		}
	}
}
