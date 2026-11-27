package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/redis/go-redis/v9"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
	spec "github.com/sh4dex/microservices-calculator/services/session"
	api "github.com/sh4dex/microservices-calculator/services/session/internal/http"
	"github.com/sh4dex/microservices-calculator/services/session/internal/service"
	"github.com/sh4dex/microservices-calculator/services/session/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	app, closeApp, err := newApp(os.Getenv("REDIS_URL"), logger)
	if err != nil {
		logger.Error("startup", "error", err.Error())
		os.Exit(1)
	}
	code := httpkit.Main(app, logger)
	closeApp()
	os.Exit(code)
}

func newApp(redisURL string, logger *slog.Logger) (http.Handler, func(), error) {
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		// The parse error can quote the URL, password included.
		return nil, nil, errors.New("REDIS_URL is missing or invalid")
	}
	// Without it a request deadline does not interrupt a read that hangs.
	options.ContextTimeoutEnabled = true
	client := redis.NewClient(options)

	router := httpkit.NewRouter(logger)
	httpkit.RegisterHealth(router, func(ctx context.Context) error { return client.Ping(ctx).Err() })
	httpkit.RegisterSpec(router, spec.OpenAPI)
	api.Register(router, service.New(store.NewRedis(client)))
	return router, func() { _ = client.Close() }, nil
}
