package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/redis/go-redis/v9"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
	spec "github.com/sh4dex/microservices-calculator/services/calculation"
	"github.com/sh4dex/microservices-calculator/services/calculation/internal/events"
	api "github.com/sh4dex/microservices-calculator/services/calculation/internal/http"
	"github.com/sh4dex/microservices-calculator/services/calculation/internal/service"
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
	// Without it the publish deadline does not interrupt a read that hangs.
	options.ContextTimeoutEnabled = true
	client := redis.NewClient(options)

	router := httpkit.NewRouter(logger)
	// Nothing to check: calculating keeps working while the event store is down.
	httpkit.RegisterHealth(router, nil)
	httpkit.RegisterSpec(router, spec.OpenAPI)
	api.Register(router, service.New(events.NewRedis(client), logger))
	return router, func() { _ = client.Close() }, nil
}
