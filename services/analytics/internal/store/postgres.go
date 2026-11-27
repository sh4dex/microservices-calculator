// Package store holds the analytics persistence.
package store

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/service"
	"github.com/sh4dex/microservices-calculator/services/analytics/migrations"
)

// Postgres counts calculations in PostgreSQL.
type Postgres struct{ pool *pgxpool.Pool }

// NewPostgres returns a store on pool.
func NewPostgres(pool *pgxpool.Pool) *Postgres { return &Postgres{pool: pool} }

// Migrate creates the tables.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		// Replicas start together, and concurrent CREATE TABLE IF NOT EXISTS can collide.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext('analytics.migrate'))"); err != nil {
			return fmt.Errorf("lock: %w", err)
		}
		if _, err := tx.Exec(ctx, migrations.Schema); err != nil {
			return fmt.Errorf("apply schema: %w", err)
		}
		return nil
	})
}

// Record counts the calculation in one transaction: all of it or nothing.
func (p *Postgres) Record(ctx context.Context, calculation service.Calculation) error {
	// Every transaction takes the operator rows in the same order, so two cannot deadlock.
	names := slices.Sorted(maps.Keys(calculation.Operators))
	counts := make([]int64, len(names))
	for i, name := range names {
		counts[i] = int64(calculation.Operators[name])
	}

	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		// First: a concurrent delivery of the same id waits here until this one ends.
		claimed, err := tx.Exec(ctx,
			"INSERT INTO processed_calculations (id) VALUES ($1) ON CONFLICT DO NOTHING", calculation.ID)
		if err != nil {
			return fmt.Errorf("claim calculation: %w", err)
		}
		if claimed.RowsAffected() == 0 {
			return nil // already counted
		}
		if _, err := tx.Exec(ctx, "UPDATE calculations SET count = count + 1 WHERE id = 1"); err != nil {
			return fmt.Errorf("count calculation: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO operations (name, count)
			SELECT * FROM unnest($1::text[], $2::bigint[])
			ON CONFLICT (name) DO UPDATE SET count = operations.count + EXCLUDED.count`, names, counts); err != nil {
			return fmt.Errorf("count operators: %w", err)
		}
		return nil
	})
}

// Totals reads the counters in one statement, so they belong to the same moment.
func (p *Postgres) Totals(ctx context.Context) (int64, map[string]int64, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT c.count, o.name, o.count
		FROM calculations c LEFT JOIN operations o ON true
		WHERE c.id = 1`)
	if err != nil {
		return 0, nil, fmt.Errorf("query totals: %w", err)
	}
	var calculations int64
	var name *string // null while no operator has been used
	var count *int64
	operators := map[string]int64{}
	if _, err := pgx.ForEachRow(rows, []any{&calculations, &name, &count}, func() error {
		if name != nil {
			operators[*name] = *count
		}
		return nil
	}); err != nil {
		return 0, nil, fmt.Errorf("read totals: %w", err)
	}
	return calculations, operators, nil
}

// Prune removes the markers older than olderThan, by the database's clock.
func (p *Postgres) Prune(ctx context.Context, olderThan time.Duration) (int64, error) {
	removed, err := p.pool.Exec(ctx,
		"DELETE FROM processed_calculations WHERE created_at < now() - make_interval(secs => $1)", olderThan.Seconds())
	if err != nil {
		return 0, fmt.Errorf("prune: %w", err)
	}
	return removed.RowsAffected(), nil
}
