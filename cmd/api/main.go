// Command api serves the query API and starts Temporal workflows.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"go.temporal.io/sdk/client"

	"github.com/mini4141/go-observability-platform/internal/api"
	"github.com/mini4141/go-observability-platform/internal/store"
	"github.com/mini4141/go-observability-platform/internal/telemetry"
	"github.com/mini4141/go-observability-platform/workflows"
)

type temporalStarter struct{ c client.Client }

func (t temporalStarter) Start(ctx context.Context, name string) (string, string, error) {
	run, err := t.c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        fmt.Sprintf("%s-%d", name, time.Now().Unix()),
		TaskQueue: workflows.TaskQueue,
	}, name)
	if err != nil {
		return "", "", err
	}
	return run.GetID(), run.GetRunID(), nil
}

func main() {
	log := telemetry.Logger("api")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	shutdown, err := telemetry.Init(ctx, "api")
	if err != nil {
		log.Error("telemetry", "err", err)
		os.Exit(1)
	}
	defer shutdown(context.Background())

	ch, err := store.OpenClickHouse(ctx, telemetry.Getenv("CLICKHOUSE_ADDR", "localhost:9000"),
		telemetry.Getenv("CLICKHOUSE_DB", "default"), telemetry.Getenv("CLICKHOUSE_USER", "default"), os.Getenv("CLICKHOUSE_PASSWORD"))
	if err != nil {
		log.Error("clickhouse", "err", err)
		os.Exit(1)
	}
	pg, err := store.OpenPostgres(ctx, os.Getenv("POSTGRES_DSN"))
	if err != nil {
		log.Error("postgres", "err", err)
		os.Exit(1)
	}
	tc, err := client.Dial(client.Options{HostPort: telemetry.Getenv("TEMPORAL_ADDR", "localhost:7233")})
	if err != nil {
		log.Error("temporal", "err", err)
		os.Exit(1)
	}
	defer tc.Close()

	reg := prometheus.NewRegistry()
	h := &api.Handler{Services: pg, Traces: ch, Starter: temporalStarter{tc}}
	srv := &http.Server{Addr: telemetry.Getenv("HTTP_ADDR", ":8080"), Handler: h.Router(reg)}
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()
	log.Info("api started", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Error("serve", "err", err)
		os.Exit(1)
	}
}
