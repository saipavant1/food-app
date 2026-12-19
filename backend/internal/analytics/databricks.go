// Package analytics ships the Postgres event outbox to Databricks using the
// SQL Statement Execution API (no extra dependencies).
package analytics

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"foodapp/internal/config"
	"foodapp/internal/store"
)

type Exporter struct {
	cfg    config.Config
	store  *store.Store
	client *http.Client
}

func New(cfg config.Config, s *store.Store) *Exporter {
	return &Exporter{cfg: cfg, store: s, client: &http.Client{Timeout: 60 * time.Second}}
}

func (e *Exporter) Enabled() bool {
	return e.cfg.DatabricksHost != "" && e.cfg.DatabricksToken != "" && e.cfg.DatabricksWarehouseID != ""
}

// Run flushes pending events every interval until ctx is cancelled.
func (e *Exporter) Run(ctx context.Context, interval time.Duration) {
	if !e.Enabled() {
		log.Println("analytics: Databricks not configured, export disabled")
		return
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := e.Flush(ctx); err != nil {
				log.Printf("analytics: flush failed: %v", err)
			}
		}
	}
}

type param struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Type  string `json:"type"`
}

func (e *Exporter) Flush(ctx context.Context) error {
	events, err := e.store.PendingEvents(ctx, 500)
	if err != nil || len(events) == 0 {
		return err
	}
	// One INSERT per batch using named parameters.
	values := ""
	params := []param{}
	ids := []int64{}
	for i, ev := range events {
		if i > 0 {
			values += ","
		}
		values += fmt.Sprintf("(:id%d, :t%d, :p%d, CAST(:c%d AS TIMESTAMP))", i, i, i, i)
		params = append(params,
			param{fmt.Sprintf("id%d", i), fmt.Sprint(ev.ID), "BIGINT"},
			param{fmt.Sprintf("t%d", i), ev.Type, "STRING"},
			param{fmt.Sprintf("p%d", i), string(ev.Payload), "STRING"},
			param{fmt.Sprintf("c%d", i), ev.CreatedAt, "STRING"},
		)
		ids = append(ids, ev.ID)
	}
	stmt := fmt.Sprintf("INSERT INTO %s (event_id, event_type, payload, created_at) VALUES %s", e.cfg.DatabricksTable, values)
	body, _ := json.Marshal(map[string]any{
		"warehouse_id": e.cfg.DatabricksWarehouseID,
		"statement":    stmt,
		"parameters":   params,
		"wait_timeout": "30s",
	})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://"+e.cfg.DatabricksHost+"/api/2.0/sql/statements", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+e.cfg.DatabricksToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var out struct {
		Status struct {
			State string                   `json:"state"`
			Error struct{ Message string } `json:"error"`
		} `json:"status"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if resp.StatusCode >= 300 || out.Status.State != "SUCCEEDED" {
		return fmt.Errorf("databricks: http %d state=%s %s", resp.StatusCode, out.Status.State, out.Status.Error.Message)
	}
	return e.store.MarkExported(ctx, ids)
}
