package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"foodapp/internal/analytics"
	"foodapp/internal/config"
	"foodapp/internal/httpapi"
	"foodapp/internal/payments"
	"foodapp/internal/store"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	if len(cfg.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET must be set to at least 32 characters (e.g. `openssl rand -hex 32`)")
	}
	st, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	if err := st.Migrate(ctx); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	go analytics.New(cfg, st).Run(ctx, 30*time.Second)

	srv := &http.Server{
		Addr: ":" + cfg.Port,
		Handler: (&httpapi.API{
			Store:          st,
			Stripe:         payments.NewStripe(cfg.StripeSecretKey, cfg.StripeWebhookSecret, cfg.StripeCurrency),
			CORSOrigin:     cfg.CORSOrigin,
			JWTSecret:      []byte(cfg.JWTSecret),
			GoogleClientID: cfg.GoogleClientID,
			HTTP:           &http.Client{Timeout: 10 * time.Second},
		}).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	log.Printf("listening on :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
