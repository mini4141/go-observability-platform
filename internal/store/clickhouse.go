package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/mini4141/go-observability-platform/db"
)

// ClickHouse stores spans and metrics.
type ClickHouse struct {
	conn driver.Conn
}

// OpenClickHouse connects to addr (host:9000) and creates the schema.
func OpenClickHouse(ctx context.Context, addr, database, user, password string) (*ClickHouse, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{addr},
		Auth: clickhouse.Auth{Database: database, Username: user, Password: password},
	})
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(ctx); err != nil {
		return nil, fmt.Errorf("clickhouse ping: %w", err)
	}
	for _, stmt := range strings.Split(db.ClickHouseSchema, ";") {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if err := conn.Exec(ctx, stmt); err != nil {
			return nil, fmt.Errorf("clickhouse schema: %w", err)
		}
	}
	return &ClickHouse{conn: conn}, nil
}

// Ping checks the connection.
func (c *ClickHouse) Ping(ctx context.Context) error { return c.conn.Ping(ctx) }

// InsertSpans writes a batch of spans.
func (c *ClickHouse) InsertSpans(ctx context.Context, spans []Span) error {
	if len(spans) == 0 {
		return nil
	}
	b, err := c.conn.PrepareBatch(ctx, "INSERT INTO spans")
	if err != nil {
		return err
	}
	for _, s := range spans {
		if err := b.Append(s.TraceID, s.SpanID, s.ParentSpanID, s.Service, s.Name, s.DurationMs, s.TS); err != nil {
			return err
		}
	}
	return b.Send()
}

// InsertMetrics writes a batch of metrics.
func (c *ClickHouse) InsertMetrics(ctx context.Context, ms []Metric) error {
	if len(ms) == 0 {
		return nil
	}
	b, err := c.conn.PrepareBatch(ctx, "INSERT INTO metrics")
	if err != nil {
		return err
	}
	for _, m := range ms {
		if err := b.Append(m.Service, m.Name, m.Value, m.TS); err != nil {
			return err
		}
	}
	return b.Send()
}

// TraceSpans returns every span of a trace in time order.
func (c *ClickHouse) TraceSpans(ctx context.Context, traceID string) ([]Span, error) {
	rows, err := c.conn.Query(ctx,
		"SELECT trace_id, span_id, parent_span_id, service, name, duration_ms, ts FROM spans WHERE trace_id = ? ORDER BY ts", traceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Span{}
	for rows.Next() {
		var s Span
		if err := rows.Scan(&s.TraceID, &s.SpanID, &s.ParentSpanID, &s.Service, &s.Name, &s.DurationMs, &s.TS); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// RecentMetrics returns the newest metrics, optionally for one service.
func (c *ClickHouse) RecentMetrics(ctx context.Context, service string, limit int) ([]Metric, error) {
	rows, err := c.conn.Query(ctx,
		"SELECT service, name, value, ts FROM metrics WHERE (? = '' OR service = ?) ORDER BY ts DESC LIMIT ?", service, service, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Metric{}
	for rows.Next() {
		var m Metric
		if err := rows.Scan(&m.Service, &m.Name, &m.Value, &m.TS); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
