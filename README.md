# FoodApp

React (Vite, TypeScript) + Go + Postgres, with Databricks for analytics.

```
frontend/   React components, pages, cart state, API client
backend/    Go API (net/http + pgx), embedded SQL migrations, Databricks exporter
databricks/ SQL to create the landing table and analytics views
```

## Login and payments
- **Login:** Google sign-in. The browser gets a Google ID token, `POST /api/auth/google` verifies it
  (audience, issuer, verified email), upserts the user and returns our own 7-day session JWT.
  Create an OAuth *Web* client in Google Cloud Console, add `http://localhost:5173` as an authorized
  JavaScript origin, and use the client ID for both `GOOGLE_CLIENT_ID` (backend) and `VITE_GOOGLE_CLIENT_ID` (frontend).
- **Payments:** `POST /api/orders` (login required) prices the cart on the server, stores the order as
  `pending_payment` and creates a Stripe PaymentIntent. The UI confirms it with Stripe's Payment Element.
  The order becomes `placed` only when Stripe's signed webhook reports success (amount and intent id are
  re-checked, and the handler is idempotent). The `order_placed` analytics event is emitted at that moment.
- **Local webhook testing:** `stripe listen --forward-to localhost:8080/api/stripe/webhook` prints the
  `whsec_...` value for `STRIPE_WEBHOOK_SECRET`. Test card: 4242 4242 4242 4242.
- Copy `.env.example` to the environment of the backend, and `frontend/.env.example` to `frontend/.env`.

## Run locally
```bash
docker compose up -d                    # Postgres
cd backend && go mod tidy && go run ./cmd/server   # API on :8080 (auto-migrates + seeds)
cd frontend && npm install && npm run dev          # UI on :5173 (proxies /api)
```

## API
| Method | Path | Purpose |
|---|---|---|
| POST | /api/auth/google | exchange Google ID token for a session token |
| GET | /api/me | current user (auth) |
| POST | /api/stripe/webhook | Stripe payment confirmation (signature-verified) |
| GET | /api/restaurants | list restaurants |
| GET | /api/restaurants/{id}/menu | menu items |
| POST | /api/orders | create order + PaymentIntent (auth; prices computed server-side) |
| POST | /api/events | record a UI analytics event |

## Analytics flow
Orders and UI events are written to the Postgres `analytics_events` outbox (orders in the
same transaction as the order). Every 30s the Go exporter sends unexported rows to the
Databricks SQL Statement API and marks them exported. Set the `DATABRICKS_*` variables
(see `.env.example`) and run `databricks/01_*.sql` then `02_*.sql` in your warehouse.
Without those variables, export is simply disabled.
# food-app
