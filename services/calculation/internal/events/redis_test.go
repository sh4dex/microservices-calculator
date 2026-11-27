package events_test

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sh4dex/microservices-calculator/services/calculation/internal/events"
	"github.com/sh4dex/microservices-calculator/services/calculation/internal/service"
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

func TestRedisPublish(t *testing.T) {
	client := startRedis(t)
	ctx := context.Background()
	event := service.Event{
		ID: "id-1", SessionID: "session-1", Expression: "5-3-1", Result: "1",
		Operators: map[string]int{"minus": 2}, At: time.Date(2026, 11, 27, 10, 30, 0, 5, time.UTC),
	}

	err := events.NewRedis(client).Publish(ctx, event)

	entries, readErr := client.XRange(ctx, "calculations.completed", "-", "+").Result()
	if err != nil || readErr != nil || len(entries) != 1 {
		t.Fatalf("errors = %v, %v; entries = %v", err, readErr, entries)
	}
	for field, want := range map[string]string{
		"id": "id-1", "sessionId": "session-1", "expression": "5-3-1", "result": "1",
		"operators": `{"minus":2}`, "at": "2026-11-27T10:30:00.000000005Z",
	} {
		t.Run("writes the field "+field, func(t *testing.T) {
			if got := entries[0].Values[field]; got != want {
				t.Errorf("got %v, want %q", got, want)
			}
		})
	}
}
