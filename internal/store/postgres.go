package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mini4141/go-observability-platform/db"
)

// Postgres stores service metadata and maintenance runs.
type Postgres struct {
	Pool *pgxpool.Pool
}

// OpenPostgres connects and creates the schema.
func OpenPostgres(ctx context.Context, dsn string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("postgres ping: %w", err)
	}
	if _, err := pool.Exec(ctx, db.PostgresSchema); err != nil {
		return nil, fmt.Errorf("postgres schema: %w", err)
	}
	return &Postgres{Pool: pool}, nil
}

// Ping checks the connection.
func (p *Postgres) Ping(ctx context.Context) error { return p.Pool.Ping(ctx) }

// UpsertService records that a service was seen now.
func (p *Postgres) UpsertService(ctx context.Context, name, env string) error {
	_, err := p.Pool.Exec(ctx,
		`INSERT INTO services (name, env, last_seen) VALUES ($1, $2, now())
		 ON CONFLICT (name, env) DO UPDATE SET last_seen = now()`, name, env)
	return err
}

// Services lists all known services.
func (p *Postgres) Services(ctx context.Context) ([]Service, error) {
	rows, err := p.Pool.Query(ctx, "SELECT id, name, env, last_seen FROM services ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Service{}
	for rows.Next() {
		var s Service
		if err := rows.Scan(&s.ID, &s.Name, &s.Env, &s.LastSeen); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// RecordRun stores a maintenance run.
func (p *Postgres) RecordRun(ctx context.Context, workflow, status string) error {
	_, err := p.Pool.Exec(ctx, "INSERT INTO maintenance_runs (workflow, status) VALUES ($1, $2)", workflow, status)
	return err
}

// Runs lists the newest maintenance runs.
func (p *Postgres) Runs(ctx context.Context, limit int) ([]Run, error) {
	rows, err := p.Pool.Query(ctx, "SELECT id, workflow, status, started_at FROM maintenance_runs ORDER BY id DESC LIMIT $1", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Run{}
	for rows.Next() {
		var r Run
		if err := rows.Scan(&r.ID, &r.Workflow, &r.Status, &r.StartedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
