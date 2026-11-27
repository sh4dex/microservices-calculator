package consumer_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/consumer"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/service"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/store"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const stream = "calculations.completed"

// start runs a container with the image of compose.yaml and returns the address of its port.
func start(t *testing.T, image, port string, options ...testcontainers.ContainerCustomizer) string {
	t.Helper()
	ctx := context.Background()
	container, err := testcontainers.Run(ctx, image, append(options, testcontainers.WithExposedPorts(port))...)
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatal(err)
	}
	address, err := container.PortEndpoint(ctx, port, "")
	if err != nil {
		t.Fatal(err)
	}
	return address
}

func uuid(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }

func publish(t *testing.T, client *redis.Client, id, operators string) {
	t.Helper()
	err := client.XAdd(context.Background(), &redis.XAddArgs{Stream: stream, Values: map[string]any{
		"id": id, "sessionId": "s1", "expression": "1+1", "result": "2",
		"operators": operators, "at": "2026-11-27T10:00:00Z",
	}}).Err()
	if err != nil {
		t.Fatal(err)
	}
}

// flaky fails the first `failures` calls, then passes on to next.
type flaky struct {
	mu       sync.Mutex
	failures int
	next     consumer.Recorder
}

func (f *flaky) Record(ctx context.Context, c service.Calculation) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failures > 0 {
		f.failures--
		return errors.New("database down")
	}
	return f.next.Record(ctx, c)
}

// run consumes until the test ends.
func run(t *testing.T, events *redis.Client, recorder consumer.Recorder) {
	t.Helper()
	c := consumer.New(events, recorder, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	c.Block, c.RetryAfter = 50*time.Millisecond, 100*time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); c.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("Run did not stop")
		}
	})
}

// The consumer is tested with the real counting, so that "counted once" means the database.
func TestConsumer(t *testing.T) {
	ctx := context.Background()
	events := redis.NewClient(&redis.Options{Addr: start(t, "redis:8.12.0-alpine", "6379/tcp",
		testcontainers.WithWaitStrategy(wait.ForLog("Ready to accept connections")))})
	t.Cleanup(func() { _ = events.Close() })
	pool, err := pgxpool.New(ctx, "postgres://postgres:test@"+start(t, "postgres:18.7-alpine", "5432/tcp",
		testcontainers.WithEnv(map[string]string{"POSTGRES_PASSWORD": "test"}),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).WithStartupTimeout(time.Minute)))+"/postgres")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := store.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	analytics := service.New(store.NewPostgres(pool))

	reset := func(t *testing.T) {
		t.Helper()
		events.FlushAll(ctx)
		if _, err := pool.Exec(ctx, "TRUNCATE processed_calculations, operations; UPDATE calculations SET count = 0"); err != nil {
			t.Fatal(err)
		}
	}
	totals := func() (calculations int64, operators map[string]int64) {
		_ = pool.QueryRow(ctx, "SELECT count FROM calculations").Scan(&calculations)
		operators = map[string]int64{}
		rows, err := pool.Query(ctx, "SELECT name, count FROM operations")
		if err != nil {
			return calculations, nil
		}
		var name string
		var count int64
		for rows.Next() {
			_ = rows.Scan(&name, &count)
			operators[name] = count
		}
		return calculations, operators
	}
	pending := func() int64 {
		p, err := events.XPending(ctx, stream, "analytics").Result()
		if err != nil {
			return -1
		}
		return p.Count
	}
	// assertSettled waits until nothing is left to do, then checks the exact totals.
	assertSettled := func(t *testing.T, calculations int64, operators map[string]int64) {
		t.Helper()
		for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
			got, gotOperators := totals()
			if got == calculations && pending() == 0 && maps.Equal(gotOperators, operators) {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("calculations = %d, operators = %v, pending = %d; want %d, %v, 0", got, gotOperators, pending(), calculations, operators)
			}
		}
	}
	// deadConsumer takes every event for itself and never acknowledges.
	deadConsumer := func() {
		events.XGroupCreateMkStream(ctx, stream, "analytics", "0")
		events.XReadGroup(ctx, &redis.XReadGroupArgs{Group: "analytics", Consumer: "dead", Streams: []string{stream, ">"}, Block: -1})
	}

	t.Run("counts every calculation published while it was down", func(t *testing.T) {
		reset(t)
		for i := range 500 {
			publish(t, events, uuid(i), `{"plus":2}`)
		}

		run(t, events, analytics)

		assertSettled(t, 500, map[string]int64{"plus": 1000})
	})

	t.Run("counts once what was recorded but not acknowledged before a crash", func(t *testing.T) {
		reset(t)
		publish(t, events, uuid(1), `{"minus":1}`)
		deadConsumer()
		if err := analytics.Record(ctx, service.Calculation{ID: uuid(1), Operators: map[string]int{"minus": 1}}); err != nil {
			t.Fatal(err)
		}

		run(t, events, analytics)

		assertSettled(t, 1, map[string]int64{"minus": 1})
	})

	t.Run("counts what a dead consumer never recorded", func(t *testing.T) {
		reset(t)
		publish(t, events, uuid(1), `{"sqrt":1}`)
		deadConsumer()

		run(t, events, analytics)

		assertSettled(t, 1, map[string]int64{"sqrt": 1})
	})

	t.Run("tries again what the database refused", func(t *testing.T) {
		reset(t)
		publish(t, events, uuid(1), `{}`)

		run(t, events, &flaky{failures: 3, next: analytics})

		assertSettled(t, 1, map[string]int64{})
	})

	t.Run("acknowledges what can never be counted and carries on", func(t *testing.T) {
		reset(t)
		events.XAdd(ctx, &redis.XAddArgs{Stream: stream, Values: map[string]any{"junk": "1"}})
		publish(t, events, uuid(1), `not json`)
		publish(t, events, uuid(2), `null`)
		publish(t, events, "not-a-uuid", `{}`)
		publish(t, events, uuid(3), `{"modulo":1}`)
		publish(t, events, uuid(4), `{"plus":1.5}`)
		publish(t, events, uuid(5), `{"plus":1}`)

		run(t, events, analytics)

		assertSettled(t, 1, map[string]int64{"plus": 1})
	})

	t.Run("carries on after the stream is lost", func(t *testing.T) {
		reset(t)
		run(t, events, analytics)
		publish(t, events, uuid(1), `{}`)
		assertSettled(t, 1, map[string]int64{})

		events.Del(ctx, stream)
		publish(t, events, uuid(2), `{}`)

		assertSettled(t, 2, map[string]int64{})
	})
}
