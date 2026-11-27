package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sh4dex/microservices-calculator/services/session/internal/store"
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

func TestRedis(t *testing.T) {
	client := startRedis(t)
	ctx := context.Background()

	t.Run("Save", func(t *testing.T) {
		t.Run("creates the key session:{id}", func(t *testing.T) {
			err := store.NewRedis(client).Save(ctx, "key-check", time.Minute)

			found, existsErr := client.Exists(ctx, "session:key-check").Result()
			if err != nil || existsErr != nil || found != 1 {
				t.Errorf("found = %d, errors = %v, %v", found, err, existsErr)
			}
		})

		t.Run("expires the key after the given TTL", func(t *testing.T) {
			err := store.NewRedis(client).Save(ctx, "ttl-check", 30*time.Minute)

			ttl, ttlErr := client.TTL(ctx, "session:ttl-check").Result()
			if err != nil || ttlErr != nil || ttl <= 29*time.Minute || ttl > 30*time.Minute {
				t.Errorf("ttl = %v, errors = %v, %v", ttl, err, ttlErr)
			}
		})
	})
}
