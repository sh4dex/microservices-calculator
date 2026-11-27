package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	app, closeApp, err := newApp(os.Getenv("DATABASE_URL"), logger)
	if err != nil {
		logger.Error("startup", "error", err.Error())
		os.Exit(1)
	}
	code := httpkit.Main(app, logger)
	closeApp()
	os.Exit(code)
}

func newApp(databaseURL string, logger *slog.Logger) (http.Handler, func(), error) {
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
	return router, pool.Close, nil
}
