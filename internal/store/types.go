// Package store holds the ClickHouse and Postgres access code.
package store

import "time"

// Span is one row of the ClickHouse spans table.
type Span struct {
	TraceID      string    `json:"trace_id"`
	SpanID       string    `json:"span_id"`
	ParentSpanID string    `json:"parent_span_id"`
	Service      string    `json:"service"`
	Name         string    `json:"name"`
	DurationMs   float64   `json:"duration_ms"`
	TS           time.Time `json:"ts"`
}

// Metric is one row of the ClickHouse metrics table.
type Metric struct {
	Service string    `json:"service"`
	Name    string    `json:"name"`
	Value   float64   `json:"value"`
	TS      time.Time `json:"ts"`
}

// Service is one row of the Postgres services table.
type Service struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	Env      string    `json:"env"`
	LastSeen time.Time `json:"last_seen"`
}

// Run is one row of the Postgres maintenance_runs table.
type Run struct {
	ID        int       `json:"id"`
	Workflow  string    `json:"workflow"`
	Status    string    `json:"status"`
	StartedAt time.Time `json:"started_at"`
}
