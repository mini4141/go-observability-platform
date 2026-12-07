//go:build integration

// Package tests holds integration tests that run against the compose stack.
package tests

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/mini4141/go-observability-platform/internal/store"
)

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func TestClickHouseSpansRoundTrip(t *testing.T) {
	ctx := context.Background()
	ch, err := store.OpenClickHouse(ctx, env("CLICKHOUSE_ADDR", "localhost:9000"), "obs", "obs", env("CLICKHOUSE_PASSWORD", "ch-local-only"))
	if err != nil {
		t.Fatal(err)
	}
	id := "itest" + time.Now().Format("150405.000")
	if err := ch.InsertSpans(ctx, []store.Span{{TraceID: id, SpanID: "s1", Service: "itest", Name: "root", DurationMs: 1, TS: time.Now()}}); err != nil {
		t.Fatal(err)
	}
	got, err := ch.TraceSpans(ctx, id)
	if err != nil || len(got) != 1 {
		t.Fatalf("got %v err %v", got, err)
	}
}

func TestPostgresServices(t *testing.T) {
	ctx := context.Background()
	pg, err := store.OpenPostgres(ctx, env("POSTGRES_DSN", "postgres://obs:obs-local-only@localhost:56432/obs?sslmode=disable"))
	if err != nil {
		t.Fatal(err)
	}
	if err := pg.UpsertService(ctx, "itest", "local"); err != nil {
		t.Fatal(err)
	}
	list, err := pg.Services(ctx)
	if err != nil || len(list) == 0 {
		t.Fatalf("got %v err %v", list, err)
	}
}
