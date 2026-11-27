package store_test

import (
	"context"
	"fmt"
	"maps"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/service"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/store"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const concurrent = 1000

// startPostgres runs the same image as compose.yaml and removes it after the test.
func startPostgres(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	container, err := testcontainers.Run(ctx, "postgres:18.7-alpine",
		testcontainers.WithEnv(map[string]string{"POSTGRES_PASSWORD": "test"}),
		testcontainers.WithExposedPorts("5432/tcp"),
		// The first start logs this once for a temporary server, then again for the real one.
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).WithStartupTimeout(time.Minute)))
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatal(err)
	}
	address, err := container.PortEndpoint(ctx, "5432/tcp", "")
	if err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, "postgres://postgres:test@"+address+"/postgres?pool_max_conns=20")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func uuid(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }

func TestPostgres(t *testing.T) {
	pool := startPostgres(t)
	ctx := context.Background()
	counts := store.NewPostgres(pool)

	// Replicas start together, so the migration must stand being run at once.
	var migrations sync.WaitGroup
	for range 8 {
		migrations.Go(func() {
			if err := store.Migrate(ctx, pool); err != nil {
				t.Errorf("migrate: %v", err)
			}
		})
	}
	migrations.Wait()

	t.Run("indexes the age that pruning searches by", func(t *testing.T) {
		var found bool

		err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_indexes
			WHERE tablename = 'processed_calculations' AND indexdef LIKE '%(created_at)')`).Scan(&found)

		if err != nil || !found {
			t.Errorf("found = %v, %v", found, err)
		}
	})

	reset := func(t *testing.T) {
		t.Helper()
		if _, err := pool.Exec(ctx, "TRUNCATE processed_calculations, operations; UPDATE calculations SET count = 0"); err != nil {
			t.Fatal(err)
		}
	}
	totals := func(t *testing.T) (calculations, processed int64, operations map[string]int64) {
		t.Helper()
		err := pool.QueryRow(ctx, "SELECT (SELECT count FROM calculations), (SELECT count(*) FROM processed_calculations)").
			Scan(&calculations, &processed)
		if err != nil {
			t.Fatal(err)
		}
		rows, err := pool.Query(ctx, "SELECT name, count FROM operations")
		if err != nil {
			t.Fatal(err)
		}
		operations = map[string]int64{}
		var name string
		var count int64
		for rows.Next() {
			if err := rows.Scan(&name, &count); err != nil {
				t.Fatal(err)
			}
			operations[name] = count
		}
		return calculations, processed, operations
	}
	assertTotals := func(t *testing.T, calculations int64, operations map[string]int64) {
		t.Helper()
		got, processed, gotOperations := totals(t)
		if got != calculations || processed != calculations || !maps.Equal(gotOperations, operations) {
			t.Errorf("calculations = %d, processed = %d, operations = %v; want %d, %v", got, processed, gotOperations, calculations, operations)
		}
	}
	// atOnce records n calculations concurrently.
	atOnce := func(t *testing.T, n int, calculation func(i int) service.Calculation) {
		t.Helper()
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i := range n {
			wg.Go(func() {
				<-start
				if err := counts.Record(ctx, calculation(i)); err != nil {
					t.Errorf("record %d: %v", i, err)
				}
			})
		}
		close(start)
		wg.Wait()
	}

	t.Run("counts a calculation and each of its operators", func(t *testing.T) {
		reset(t)

		err := counts.Record(ctx, service.Calculation{ID: uuid(1), Operators: map[string]int{"minus": 2, "negation": 1}})

		if err != nil {
			t.Fatal(err)
		}
		assertTotals(t, 1, map[string]int64{"minus": 2, "negation": 1})
	})

	t.Run("counts a calculation without operators", func(t *testing.T) {
		reset(t)

		if err := counts.Record(ctx, service.Calculation{ID: uuid(1)}); err != nil {
			t.Fatal(err)
		}

		assertTotals(t, 1, map[string]int64{})
	})

	t.Run("counts 1000 simultaneous calculations exactly", func(t *testing.T) {
		reset(t)

		atOnce(t, concurrent, func(i int) service.Calculation {
			return service.Calculation{ID: uuid(i), Operators: map[string]int{"plus": 1, "multiplication": 3}}
		})

		assertTotals(t, concurrent, map[string]int64{"plus": concurrent, "multiplication": 3 * concurrent})
	})

	t.Run("counts 1000 simultaneous deliveries of one calculation once", func(t *testing.T) {
		reset(t)

		atOnce(t, concurrent, func(int) service.Calculation {
			return service.Calculation{ID: uuid(7), Operators: map[string]int{"division": 2}}
		})

		assertTotals(t, 1, map[string]int64{"division": 2})
	})

	t.Run("does not deadlock on calculations sharing operators", func(t *testing.T) {
		reset(t)
		names := []string{"minus", "multiplication", "plus", "power", "sqrt"}

		atOnce(t, concurrent, func(i int) service.Calculation {
			first, second := names[i%len(names)], names[len(names)-1-i%len(names)]
			operators := map[string]int{first: 1}
			operators[second]++
			return service.Calculation{ID: uuid(i), Operators: operators}
		})

		_, _, got := totals(t)
		var sum int64
		for _, count := range got {
			sum += count
		}
		if sum != 2*concurrent {
			t.Errorf("operator total = %d (%v), want %d", sum, got, 2*concurrent)
		}
	})

	t.Run("changes nothing when it fails half way, so it can be tried again", func(t *testing.T) {
		reset(t)
		_, err := pool.Exec(ctx, "ALTER TABLE operations ADD CONSTRAINT break CHECK (name <> 'sqrt')")
		if err != nil {
			t.Fatal(err)
		}
		calculation := service.Calculation{ID: uuid(1), Operators: map[string]int{"plus": 1, "sqrt": 1}}

		failed := counts.Record(ctx, calculation)

		if failed == nil {
			t.Fatal("no error")
		}
		assertTotals(t, 0, map[string]int64{})
		if _, err := pool.Exec(ctx, "ALTER TABLE operations DROP CONSTRAINT break"); err != nil {
			t.Fatal(err)
		}
		if err := counts.Record(ctx, calculation); err != nil {
			t.Fatal(err)
		}
		assertTotals(t, 1, map[string]int64{"plus": 1, "sqrt": 1})
	})

	t.Run("keeps the counts when migrated again", func(t *testing.T) {
		reset(t)
		_ = counts.Record(ctx, service.Calculation{ID: uuid(1)})

		if err := store.Migrate(ctx, pool); err != nil {
			t.Fatal(err)
		}

		assertTotals(t, 1, map[string]int64{})
	})

	t.Run("reads zero totals from an empty database", func(t *testing.T) {
		reset(t)

		calculations, operators, err := counts.Totals(ctx)

		if err != nil || calculations != 0 || len(operators) != 0 {
			t.Errorf("got %d %v %v", calculations, operators, err)
		}
	})

	t.Run("reads what was recorded", func(t *testing.T) {
		reset(t)
		_ = counts.Record(ctx, service.Calculation{ID: uuid(1), Operators: map[string]int{"minus": 2, "plus": 1}})
		_ = counts.Record(ctx, service.Calculation{ID: uuid(2)})

		calculations, operators, err := counts.Totals(ctx)

		if err != nil || calculations != 2 || !maps.Equal(operators, map[string]int64{"minus": 2, "plus": 1}) {
			t.Errorf("got %d %v %v", calculations, operators, err)
		}
	})

	t.Run("stores nothing about who calculated", func(t *testing.T) {
		var columns string
		err := pool.QueryRow(ctx, `SELECT string_agg(table_name || '.' || column_name, ' ' ORDER BY table_name, column_name)
			FROM information_schema.columns WHERE table_schema = 'public'`).Scan(&columns)

		want := "calculations.count calculations.id operations.count operations.name processed_calculations.created_at processed_calculations.id"
		if err != nil || columns != want {
			t.Errorf("columns = %q, %v", columns, err)
		}
	})
}

func TestPostgresPrune(t *testing.T) {
	pool := startPostgres(t)
	ctx := context.Background()
	counts := store.NewPostgres(pool)
	if err := store.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	for n := range 3 {
		if err := counts.Record(ctx, service.Calculation{ID: uuid(n), Operators: map[string]int{"plus": 1}}); err != nil {
			t.Fatal(err)
		}
	}
	// Two of the three markers are made older.
	for n, age := range map[int]string{0: "8 days", 1: "6 days"} {
		if _, err := pool.Exec(ctx, "UPDATE processed_calculations SET created_at = now() - $1::interval WHERE id = $2", age, uuid(n)); err != nil {
			t.Fatal(err)
		}
	}

	removed, err := counts.Prune(ctx, 7*24*time.Hour)

	if err != nil || removed != 1 {
		t.Errorf("removed = %d, %v", removed, err)
	}
	var kept string
	if err := pool.QueryRow(ctx, "SELECT string_agg(right(id::text, 1), '' ORDER BY id) FROM processed_calculations").Scan(&kept); err != nil || kept != "12" {
		t.Errorf("kept = %q, %v", kept, err)
	}
	if calculations, operators, err := counts.Totals(ctx); err != nil || calculations != 3 || operators["plus"] != 3 {
		t.Errorf("totals changed: %d %v %v", calculations, operators, err)
	}
}
