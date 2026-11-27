package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
	spec "github.com/sh4dex/microservices-calculator/services/analytics"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/consumer"
	api "github.com/sh4dex/microservices-calculator/services/analytics/internal/http"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/service"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/status"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/store"
)

const (
	migrationTimeout = 30 * time.Second
	pruneInterval    = time.Hour
)

// application is the service wired to its stores.
type application struct {
	handler http.Handler
	migrate func(context.Context) error
	// consume counts events until its context is cancelled.
	consume func(context.Context)
	// prune forgets old counted ids until its context is cancelled.
	prune func(context.Context)
	close func()
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	app, err := newApp(os.Getenv("DATABASE_URL"), os.Getenv("EVENTS_REDIS_URL"), os.Getenv("STATUS_TARGETS"), logger)
	if err != nil {
		logger.Error("startup", "error", err.Error())
		os.Exit(1)
	}
	ctx, stop := context.WithCancel(context.Background())
	var consuming sync.WaitGroup
	// The healthcheck run of the binary only probes the running server.
	if !slices.Contains(os.Args[1:], "-healthcheck") {
		migration, cancel := context.WithTimeout(ctx, migrationTimeout)
		err := app.migrate(migration)
		cancel()
		if err != nil {
			logger.Error("startup", "error", err.Error())
			os.Exit(1)
		}
		consuming.Go(func() { app.consume(ctx) })
		consuming.Go(func() { app.prune(ctx) })
	}
	code := httpkit.Main(app.handler, logger)
	stop()
	consuming.Wait()
	app.close()
	os.Exit(code)
}

func newApp(databaseURL, eventsURL, statusTargets string, logger *slog.Logger) (*application, error) {
	targets, err := status.Parse(statusTargets)
	if err != nil {
		return nil, fmt.Errorf("STATUS_TARGETS: %w", err)
	}
	// pgx also accepts empty and keyword/value strings, so the scheme is checked here.
	if !strings.HasPrefix(databaseURL, "postgres://") && !strings.HasPrefix(databaseURL, "postgresql://") {
		return nil, errors.New("DATABASE_URL must be a postgres:// URL")
	}
	eventsOptions, err := redis.ParseURL(eventsURL)
	if err != nil {
		// The parse error can quote the URL, password included.
		return nil, errors.New("EVENTS_REDIS_URL is missing or invalid")
	}
	eventsOptions.ContextTimeoutEnabled = true
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		return nil, errors.New("DATABASE_URL is invalid")
	}
	events := redis.NewClient(eventsOptions)
	analytics := service.New(store.NewPostgres(pool))

	router := httpkit.NewRouter(logger)
	// Only the database is critical: totals can be read while events are down.
	httpkit.RegisterHealth(router, pool.Ping)
	httpkit.RegisterSpec(router, spec.OpenAPI)
	api.Register(router, analytics)
	api.RegisterDocs(router, status.NewChecker(targets))
	return &application{
		handler: router,
		migrate: func(ctx context.Context) error { return store.Migrate(ctx, pool) },
		consume: consumer.New(events, analytics, logger).Run,
		prune:   func(ctx context.Context) { analytics.KeepPruning(ctx, pruneInterval, logger) },
		close: func() {
			_ = events.Close()
			pool.Close()
		},
	}, nil
}
