// Package targets health-checks the sample MySQL and MongoDB databases the collector monitors.
package targets

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/mini4141/go-observability-platform/internal/store"
)

// Result is one health check outcome.
type Result struct {
	Target string
	Up     bool
	Value  float64 // tables for MySQL, databases for MongoDB
}

// CheckMySQL runs one read-only query: it counts the tables the server knows.
func CheckMySQL(ctx context.Context, dsn string) Result {
	r := Result{Target: "mysql"}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return r
	}
	defer db.Close()
	var n int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.tables").Scan(&n); err != nil {
		return r
	}
	r.Up, r.Value = true, float64(n)
	return r
}

// CheckMongo pings the server and counts its databases.
func CheckMongo(ctx context.Context, uri string) Result {
	r := Result{Target: "mongodb"}
	c, err := mongo.Connect(ctx, options.Client().ApplyURI(uri).SetServerSelectionTimeout(3*time.Second))
	if err != nil {
		return r
	}
	defer c.Disconnect(ctx)
	names, err := c.ListDatabaseNames(ctx, map[string]any{})
	if err != nil {
		return r
	}
	r.Up, r.Value = true, float64(len(names))
	return r
}

// Metrics turns results into rows for the metrics table.
func Metrics(rs []Result, now time.Time) []store.Metric {
	var out []store.Metric
	for _, r := range rs {
		up := 0.0
		if r.Up {
			up = 1
		}
		out = append(out,
			store.Metric{Service: r.Target, Name: "target_up", Value: up, TS: now},
			store.Metric{Service: r.Target, Name: "target_objects", Value: r.Value, TS: now})
	}
	return out
}
