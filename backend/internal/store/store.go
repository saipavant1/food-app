package store

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

type Store struct{ Pool *pgxpool.Pool }

func New(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}
	return &Store{Pool: pool}, nil
}

// Migrate runs every embedded .sql file in name order. Files are idempotent.
func (s *Store) Migrate(ctx context.Context) error {
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return err
	}
	names := []string{}
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	for _, n := range names {
		sql, _ := migrationsFS.ReadFile("migrations/" + n)
		if _, err := s.Pool.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("migration %s: %w", n, err)
		}
	}
	return nil
}

type Restaurant struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Cuisine  string  `json:"cuisine"`
	ImageURL string  `json:"imageUrl"`
	Rating   float64 `json:"rating"`
}

type MenuItem struct {
	ID           int64  `json:"id"`
	RestaurantID int64  `json:"restaurantId"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	PriceCents   int    `json:"priceCents"`
	ImageURL     string `json:"imageUrl"`
}

type OrderLine struct {
	MenuItemID int64 `json:"menuItemId"`
	Quantity   int   `json:"quantity"`
}

type OrderInput struct {
	RestaurantID int64       `json:"restaurantId"`
	Items        []OrderLine `json:"items"`
}

type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type Order struct {
	ID         int64  `json:"id"`
	Status     string `json:"status"`
	TotalCents int    `json:"totalCents"`
}

func (s *Store) ListRestaurants(ctx context.Context) ([]Restaurant, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id, name, cuisine, image_url, rating::float8 FROM restaurants ORDER BY rating DESC, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Restaurant{}
	for rows.Next() {
		var r Restaurant
		if err := rows.Scan(&r.ID, &r.Name, &r.Cuisine, &r.ImageURL, &r.Rating); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ListMenu(ctx context.Context, restaurantID int64) ([]MenuItem, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id, restaurant_id, name, description, price_cents, image_url
		FROM menu_items WHERE restaurant_id=$1 AND available ORDER BY id`, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MenuItem{}
	for rows.Next() {
		var m MenuItem
		if err := rows.Scan(&m.ID, &m.RestaurantID, &m.Name, &m.Description, &m.PriceCents, &m.ImageURL); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

var ErrInvalidOrder = errors.New("invalid order")

// CreateOrder prices items server-side (never trust client prices) and stores
// the order as pending_payment. The analytics event is emitted by MarkOrderPaid.
func (s *Store) CreateOrder(ctx context.Context, user *User, in OrderInput) (*Order, error) {
	if len(in.Items) == 0 {
		return nil, ErrInvalidOrder
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	total := 0
	type priced struct {
		id         int64
		qty, price int
	}
	lines := []priced{}
	for _, it := range in.Items {
		if it.Quantity <= 0 {
			return nil, ErrInvalidOrder
		}
		var price int
		err := tx.QueryRow(ctx, `SELECT price_cents FROM menu_items WHERE id=$1 AND restaurant_id=$2 AND available`,
			it.MenuItemID, in.RestaurantID).Scan(&price)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidOrder
		} else if err != nil {
			return nil, err
		}
		total += price * it.Quantity
		lines = append(lines, priced{it.MenuItemID, it.Quantity, price})
	}

	o := &Order{Status: "pending_payment", TotalCents: total}
	if err := tx.QueryRow(ctx, `INSERT INTO orders (restaurant_id, customer_name, user_id, total_cents) VALUES ($1,$2,$3,$4) RETURNING id`,
		in.RestaurantID, user.Name, user.ID, total).Scan(&o.ID); err != nil {
		return nil, err
	}
	for _, l := range lines {
		if _, err := tx.Exec(ctx, `INSERT INTO order_items (order_id, menu_item_id, quantity, unit_price_cents) VALUES ($1,$2,$3,$4)`,
			o.ID, l.id, l.qty, l.price); err != nil {
			return nil, err
		}
	}
	return o, tx.Commit(ctx)
}

// RecordEvent stores a client/server analytics event in the outbox.
func (s *Store) RecordEvent(ctx context.Context, typ string, payload json.RawMessage) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO analytics_events (event_type, payload) VALUES ($1,$2)`, typ, payload)
	return err
}

type Event struct {
	ID        int64
	Type      string
	Payload   json.RawMessage
	CreatedAt string
}

func (s *Store) PendingEvents(ctx context.Context, limit int) ([]Event, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id, event_type, payload, to_char(created_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS"Z"')
		FROM analytics_events WHERE exported_at IS NULL ORDER BY id LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.Type, &e.Payload, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) MarkExported(ctx context.Context, ids []int64) error {
	_, err := s.Pool.Exec(ctx, `UPDATE analytics_events SET exported_at=now() WHERE id = ANY($1)`, ids)
	return err
}

// UpsertUser creates or updates a user from a verified Google profile.
func (s *Store) UpsertUser(ctx context.Context, sub, email, name string) (*User, error) {
	u := &User{}
	err := s.Pool.QueryRow(ctx, `INSERT INTO users (google_sub, email, name) VALUES ($1,$2,$3)
		ON CONFLICT (google_sub) DO UPDATE SET email=EXCLUDED.email, name=EXCLUDED.name
		RETURNING id, email, name`, sub, email, name).Scan(&u.ID, &u.Email, &u.Name)
	return u, err
}

func (s *Store) GetUser(ctx context.Context, id int64) (*User, error) {
	u := &User{}
	err := s.Pool.QueryRow(ctx, `SELECT id, email, name FROM users WHERE id=$1`, id).Scan(&u.ID, &u.Email, &u.Name)
	return u, err
}

func (s *Store) SetPaymentIntent(ctx context.Context, orderID int64, intentID string) error {
	_, err := s.Pool.Exec(ctx, `UPDATE orders SET payment_intent_id=$2 WHERE id=$1`, orderID, intentID)
	return err
}

// MarkOrderPaid flips a pending order to placed and emits the order_placed
// analytics event, atomically. It is idempotent (Stripe retries webhooks) and
// only succeeds when the intent id and amount match what we stored.
func (s *Store) MarkOrderPaid(ctx context.Context, orderID int64, intentID string, amountCents int) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var restaurantID int64
	var userID *int64
	var total int
	err = tx.QueryRow(ctx, `UPDATE orders SET status='placed'
		WHERE id=$1 AND payment_intent_id=$2 AND total_cents=$3 AND status='pending_payment'
		RETURNING restaurant_id, user_id, total_cents`, orderID, intentID, amountCents).Scan(&restaurantID, &userID, &total)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // already processed, or mismatch: nothing to do
	} else if err != nil {
		return err
	}
	var items int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM order_items WHERE order_id=$1`, orderID).Scan(&items); err != nil {
		return err
	}
	payload, _ := json.Marshal(map[string]any{
		"order_id": orderID, "restaurant_id": restaurantID, "user_id": userID, "total_cents": total, "item_count": items,
	})
	if _, err := tx.Exec(ctx, `INSERT INTO analytics_events (event_type, payload) VALUES ('order_placed', $1)`, payload); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
