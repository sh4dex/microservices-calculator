package consumer_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sh4dex/microservices-calculator/services/history/internal/consumer"
	"github.com/sh4dex/microservices-calculator/services/history/internal/service"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const stream = "calculations.completed"

// startRedis runs the same image as compose.yaml and removes it after the test.
func startRedis(t *testing.T) *redis.Client {
	t.Helper()
	ctx := context.Background()
	container, err := testcontainers.Run(ctx, "redis:8.12.0-alpine",
		testcontainers.WithExposedPorts("6379/tcp"),
		testcontainers.WithWaitStrategy(wait.ForLog("Ready to accept connections")))
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatal(err)
	}
	address, err := container.PortEndpoint(ctx, "6379/tcp", "")
	if err != nil {
		t.Fatal(err)
	}
	client := redis.NewClient(&redis.Options{Addr: address})
	t.Cleanup(func() { _ = client.Close() })
	return client
}

// recorder fails the first `failures` calls, then keeps what it is given.
type recorder struct {
	mu       sync.Mutex
	failures int
	got      map[string]service.Entry
}

func (r *recorder) Record(_ context.Context, session string, entry service.Entry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failures > 0 {
		r.failures--
		return errors.New("store down")
	}
	r.got[session+"/"+entry.ID] = entry
	return nil
}

func (r *recorder) entry(key string) (service.Entry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	entry, found := r.got[key]
	return entry, found
}

func publish(t *testing.T, client *redis.Client, id string) {
	t.Helper()
	err := client.XAdd(context.Background(), &redis.XAddArgs{Stream: stream, Values: map[string]any{
		"id": id, "sessionId": "s1", "expression": "1+1", "result": "2",
		"operators": `{"plus":1}`, "at": "2026-11-27T10:00:00.5Z",
	}}).Err()
	if err != nil {
		t.Fatal(err)
	}
}

// stopper asks the consumer to stop while it records.
type stopper struct {
	stop  context.CancelFunc
	calls int
}

func (s *stopper) Record(context.Context, string, service.Entry) error {
	s.calls++
	s.stop()
	return nil
}

// run consumes until the test ends.
func run(t *testing.T, client *redis.Client, r *recorder) {
	t.Helper()
	c := consumer.New(client, r, slog.New(slog.NewJSONHandler(io.Discard, nil)))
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

func eventually(t *testing.T, what string, condition func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); !condition(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("never: %s", what)
		}
	}
}

func TestConsumer(t *testing.T) {
	client := startRedis(t)
	ctx := context.Background()
	fresh := func(t *testing.T) *recorder {
		t.Helper()
		client.FlushAll(ctx)
		return &recorder{got: map[string]service.Entry{}}
	}
	pending := func() int64 {
		p, err := client.XPending(ctx, stream, "history").Result()
		if err != nil {
			return -1
		}
		return p.Count
	}
	recorded := func(r *recorder, id string) func() bool {
		return func() bool { _, found := r.entry("s1/" + id); return found }
	}

	t.Run("records and acknowledges events, including ones published before it started", func(t *testing.T) {
		r := fresh(t)
		publish(t, client, "before")

		run(t, client, r)
		publish(t, client, "after")

		eventually(t, "both recorded", func() bool { return recorded(r, "before")() && recorded(r, "after")() })
		eventually(t, "both acknowledged", func() bool { return pending() == 0 })
		want := service.Entry{ID: "after", Expression: "1+1", Result: "2", At: time.Date(2026, 11, 27, 10, 0, 0, 5e8, time.UTC)}
		if got, _ := r.entry("s1/after"); got != want {
			t.Errorf("entry = %+v", got)
		}
	})

	t.Run("delivers again what could not be recorded", func(t *testing.T) {
		r := fresh(t)
		r.failures = 2
		publish(t, client, "retried")

		run(t, client, r)

		eventually(t, "recorded after failures", recorded(r, "retried"))
		eventually(t, "acknowledged", func() bool { return pending() == 0 })
	})

	t.Run("takes over what a dead consumer left unacknowledged", func(t *testing.T) {
		r := fresh(t)
		publish(t, client, "orphan")
		client.XGroupCreate(ctx, stream, "history", "0")
		client.XReadGroup(ctx, &redis.XReadGroupArgs{Group: "history", Consumer: "dead", Streams: []string{stream, ">"}, Block: -1})

		run(t, client, r)

		eventually(t, "claimed", recorded(r, "orphan"))
	})

	t.Run("drops a malformed event without blocking the others", func(t *testing.T) {
		r := fresh(t)
		for _, values := range []map[string]any{
			{"junk": "1"},
			{"id": "x", "sessionId": "", "expression": "1", "result": "1", "at": "2026-11-27T10:00:00Z"},
			{"id": "y", "sessionId": "s1", "expression": "1", "result": "1", "at": "yesterday"},
		} {
			client.XAdd(ctx, &redis.XAddArgs{Stream: stream, Values: values})
		}
		publish(t, client, "good")

		run(t, client, r)

		eventually(t, "good one recorded", recorded(r, "good"))
		eventually(t, "all acknowledged", func() bool { return pending() == 0 })
		if len(r.got) != 1 {
			t.Errorf("recorded %v", r.got)
		}
	})

	t.Run("starts no other event once it is stopping", func(t *testing.T) {
		fresh(t)
		publish(t, client, "one")
		publish(t, client, "two")
		stopping, cancel := context.WithCancel(ctx)
		defer cancel()
		r := &stopper{stop: cancel}

		consumer.New(client, r, slog.New(slog.NewJSONHandler(io.Discard, nil))).Run(stopping)

		if r.calls != 1 {
			t.Errorf("recorded %d events, want 1", r.calls)
		}
	})

	t.Run("carries on after the stream is lost", func(t *testing.T) {
		r := fresh(t)
		run(t, client, r)
		publish(t, client, "first")
		eventually(t, "first recorded", recorded(r, "first"))

		client.Del(ctx, stream)
		publish(t, client, "second")

		eventually(t, "second recorded", recorded(r, "second"))
	})
}
