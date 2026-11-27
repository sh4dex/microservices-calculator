package store_test

import (
	"context"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sh4dex/microservices-calculator/services/history/internal/service"
	"github.com/sh4dex/microservices-calculator/services/history/internal/store"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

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

func entry(id string) service.Entry {
	return service.Entry{ID: id, Expression: "1+1", Result: "2", At: time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)}
}

func TestRedis(t *testing.T) {
	client := startRedis(t)
	history := store.NewRedis(client)
	ctx := context.Background()
	add := func(t *testing.T, session string, e service.Entry) {
		t.Helper()
		if err := history.Add(ctx, session, e, 30*time.Minute); err != nil {
			t.Fatal(err)
		}
	}
	list := func(t *testing.T, session string) []service.Entry {
		t.Helper()
		entries, err := history.List(ctx, session, 30*time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		return entries
	}

	t.Run("returns what was added, the last one first", func(t *testing.T) {
		add(t, "order", entry("a"))
		add(t, "order", entry("b"))

		got := list(t, "order")

		if len(got) != 2 || got[0] != entry("b") || got[1] != entry("a") {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("keeps only the last 50", func(t *testing.T) {
		for i := range 53 {
			add(t, "trim", entry("trim-"+strconv.Itoa(i)))
		}

		got := list(t, "trim")

		if len(got) != 50 || got[0].ID != "trim-52" || got[49].ID != "trim-3" {
			t.Errorf("%d entries, first %q", len(got), got[0].ID)
		}
	})

	t.Run("expires with the given TTL", func(t *testing.T) {
		add(t, "ttl", entry("ttl-1"))

		for _, key := range []string{"history:ttl", "history:seen:ttl-1"} {
			ttl, err := client.TTL(ctx, key).Result()

			if err != nil || ttl <= 29*time.Minute || ttl > 30*time.Minute {
				t.Errorf("%s: ttl = %v, %v", key, ttl, err)
			}
		}
	})

	t.Run("restarts the TTL when read", func(t *testing.T) {
		add(t, "read", entry("read-1"))
		client.Expire(ctx, "history:read", time.Minute)

		list(t, "read")

		if ttl := client.TTL(ctx, "history:read").Val(); ttl <= 29*time.Minute {
			t.Errorf("ttl = %v", ttl)
		}
	})

	t.Run("adds a redelivered entry once, even concurrently", func(t *testing.T) {
		var wg sync.WaitGroup
		for range 20 {
			wg.Go(func() { _ = history.Add(ctx, "twice", entry("same"), time.Minute) })
		}
		wg.Wait()

		if got := list(t, "twice"); len(got) != 1 {
			t.Errorf("%d entries", len(got))
		}
	})

	t.Run("clears only the list of the session", func(t *testing.T) {
		add(t, "cleared", entry("cleared-1"))
		add(t, "kept", entry("kept-1"))

		err := history.Clear(ctx, "cleared")

		if err != nil || len(list(t, "cleared")) != 0 || len(list(t, "kept")) != 1 {
			t.Errorf("err = %v, cleared = %v, kept = %v", err, list(t, "cleared"), list(t, "kept"))
		}
	})

	t.Run("does not bring back a cleared entry that is delivered again", func(t *testing.T) {
		add(t, "redelivered", entry("again-1"))
		_ = history.Clear(ctx, "redelivered")

		add(t, "redelivered", entry("again-1"))

		if got := list(t, "redelivered"); len(got) != 0 {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("clears an empty history without complaint", func(t *testing.T) {
		if err := history.Clear(ctx, "never-used"); err != nil {
			t.Error(err)
		}
	})

	t.Run("shows a session nothing of another", func(t *testing.T) {
		add(t, "mine", entry("mine-1"))

		if got := list(t, "theirs"); len(got) != 0 {
			t.Errorf("got %+v", got)
		}
	})
}
