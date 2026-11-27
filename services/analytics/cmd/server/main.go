package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/store"
)

const migrationTimeout = 30 * time.Second

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	app, pool, err := newApp(os.Getenv("DATABASE_URL"), logger)
	if err != nil {
		logger.Error("startup", "error", err.Error())
		os.Exit(1)
	}
	// The healthcheck run of the binary only probes the running server.
	if !slices.Contains(os.Args[1:], "-healthcheck") {
		ctx, cancel := context.WithTimeout(context.Background(), migrationTimeout)
		err := store.Migrate(ctx, pool)
		cancel()
		if err != nil {
			logger.Error("startup", "error", err.Error())
			os.Exit(1)
		}
	}
	code := httpkit.Main(app, logger)
	pool.Close()
	os.Exit(code)
}

func newApp(databaseURL string, logger *slog.Logger) (http.Handler, *pgxpool.Pool, error) {
	// pgx also accepts empty and keyword/value strings, so the scheme is checked here.
	if !strings.HasPrefix(databaseURL, "postgres://") && !strings.HasPrefix(databaseURL, "postgresql://") {
		return nil, nil, errors.New("DATABASE_URL must be a postgres:// URL")
	}
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		return nil, nil, errors.New("DATABASE_URL is invalid")
	}

	router := httpkit.NewRouter(logger)
	httpkit.RegisterHealth(router, pool.Ping)
	return router, pool, nil
}
