package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"sync"

	"github.com/redis/go-redis/v9"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
	spec "github.com/sh4dex/microservices-calculator/services/history"
	"github.com/sh4dex/microservices-calculator/services/history/internal/consumer"
	api "github.com/sh4dex/microservices-calculator/services/history/internal/http"
	"github.com/sh4dex/microservices-calculator/services/history/internal/service"
	"github.com/sh4dex/microservices-calculator/services/history/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	app, consume, closeApp, err := newApp(os.Getenv("REDIS_URL"), os.Getenv("EVENTS_REDIS_URL"), logger)
	if err != nil {
		logger.Error("startup", "error", err.Error())
		os.Exit(1)
	}
	ctx, stop := context.WithCancel(context.Background())
	var consuming sync.WaitGroup
	// The healthcheck run of the binary must not take events.
	if !slices.Contains(os.Args[1:], "-healthcheck") {
		consuming.Go(func() { consume(ctx) })
	}
	code := httpkit.Main(app, logger)
	stop()
	consuming.Wait()
	closeApp()
	os.Exit(code)
}

// newApp returns the HTTP handler, the event consumer to run beside it and the cleanup.
func newApp(historyURL, eventsURL string, logger *slog.Logger) (http.Handler, func(context.Context), func(), error) {
	historyClient, err := newClient(historyURL, "REDIS_URL")
	if err != nil {
		return nil, nil, nil, err
	}
	eventsClient, err := newClient(eventsURL, "EVENTS_REDIS_URL")
	if err != nil {
		return nil, nil, nil, err
	}
	history := service.New(store.NewRedis(historyClient))

	router := httpkit.NewRouter(logger)
	// Only the history store is critical: past entries can be read while events are down.
	httpkit.RegisterHealth(router, func(ctx context.Context) error { return historyClient.Ping(ctx).Err() })
	httpkit.RegisterSpec(router, spec.OpenAPI)
	api.Register(router, history)
	closeApp := func() {
		_ = historyClient.Close()
		_ = eventsClient.Close()
	}
	return router, consumer.New(eventsClient, history, logger).Run, closeApp, nil
}

func newClient(url, variable string) (*redis.Client, error) {
	options, err := redis.ParseURL(url)
	if err != nil {
		// The parse error can quote the URL, password included.
		return nil, errors.New(variable + " is missing or invalid")
	}
	// A request deadline then also interrupts a server that never replies.
	options.ContextTimeoutEnabled = true
	return redis.NewClient(options), nil
}
