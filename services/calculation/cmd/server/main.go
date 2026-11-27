package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/sh4dex/microservices-calculator/libs/httpkit"
	api "github.com/sh4dex/microservices-calculator/services/calculation/internal/http"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	os.Exit(httpkit.Main(newApp(logger), logger))
}

func newApp(logger *slog.Logger) http.Handler {
	router := httpkit.NewRouter(logger)
	// Nothing to check: calculating keeps working while the event store is down.
	httpkit.RegisterHealth(router, nil)
	api.Register(router)
	return router
}
