package config

import "os"

type Config struct {
	Port        string
	DatabaseURL string
	CORSOrigin  string

	JWTSecret      string // signs our session tokens
	GoogleClientID string

	StripeSecretKey     string
	StripeWebhookSecret string
	StripeCurrency      string

	// Databricks (optional: analytics export is disabled when unset)
	DatabricksHost        string // e.g. adb-123.4.azuredatabricks.net
	DatabricksToken       string
	DatabricksWarehouseID string
	DatabricksTable       string // catalog.schema.table
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func Load() Config {
	return Config{
		Port:                  getenv("PORT", "8080"),
		DatabaseURL:           getenv("DATABASE_URL", "postgres://foodapp:foodapp@localhost:5432/foodapp?sslmode=disable"),
		CORSOrigin:            getenv("CORS_ORIGIN", "http://localhost:5173"),
		JWTSecret:             os.Getenv("JWT_SECRET"),
		GoogleClientID:        os.Getenv("GOOGLE_CLIENT_ID"),
		StripeSecretKey:       os.Getenv("STRIPE_SECRET_KEY"),
		StripeWebhookSecret:   os.Getenv("STRIPE_WEBHOOK_SECRET"),
		StripeCurrency:        getenv("STRIPE_CURRENCY", "usd"),
		DatabricksHost:        os.Getenv("DATABRICKS_HOST"),
		DatabricksToken:       os.Getenv("DATABRICKS_TOKEN"),
		DatabricksWarehouseID: os.Getenv("DATABRICKS_WAREHOUSE_ID"),
		DatabricksTable:       getenv("DATABRICKS_TABLE", "main.foodapp.raw_events"),
	}
}
