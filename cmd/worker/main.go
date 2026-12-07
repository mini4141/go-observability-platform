// Command worker runs the Temporal maintenance workflows.
package main

import (
	"context"
	"os"
	"os/signal"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"

	"github.com/mini4141/go-observability-platform/internal/store"
	"github.com/mini4141/go-observability-platform/internal/telemetry"
	"github.com/mini4141/go-observability-platform/workflows"
)

func main() {
	log := telemetry.Logger("worker")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	pg, err := store.OpenPostgres(ctx, os.Getenv("POSTGRES_DSN"))
	if err != nil {
		log.Error("postgres", "err", err)
		os.Exit(1)
	}
	c, err := client.Dial(client.Options{HostPort: telemetry.Getenv("TEMPORAL_ADDR", "localhost:7233")})
	if err != nil {
		log.Error("temporal", "err", err)
		os.Exit(1)
	}
	defer c.Close()

	w := worker.New(c, workflows.TaskQueue, worker.Options{})
	w.RegisterWorkflowWithOptions(workflows.BackupPostgres, workflowName("BackupPostgres"))
	w.RegisterWorkflowWithOptions(workflows.RebuildIndex, workflowName("RebuildIndex"))
	acts := &workflows.Activities{PG: pg, Bucket: os.Getenv("BACKUP_BUCKET"), Dir: telemetry.Getenv("BACKUP_DIR", "/backups")}
	w.RegisterActivity(acts)
	log.Info("worker started", "queue", workflows.TaskQueue)
	if err := w.Run(worker.InterruptCh()); err != nil {
		log.Error("worker", "err", err)
		os.Exit(1)
	}
}

func workflowName(n string) workflow.RegisterOptions { return workflow.RegisterOptions{Name: n} }
