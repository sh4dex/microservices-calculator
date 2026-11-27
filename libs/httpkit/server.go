package httpkit

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

const (
	shutdownTimeout    = 10 * time.Second
	healthcheckTimeout = 2 * time.Second
	defaultPort        = "8080"
)

// NewServer returns a server with the timeouts that net/http leaves unset.
func NewServer(handler http.Handler) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

// Serve serves on ln until ctx is cancelled, then waits for in-flight requests.
func Serve(ctx context.Context, ln net.Listener, handler http.Handler) error {
	server := NewServer(handler)
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(ln) }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	err := server.Shutdown(shutdownCtx)
	if served := <-failed; !errors.Is(served, http.ErrServerClosed) {
		return errors.Join(err, served)
	}
	return err
}

// Run serves handler on port, or with the -healthcheck argument probes the
// server already running there. It returns the process exit code.
func Run(ctx context.Context, args []string, port string, handler http.Handler, logger *slog.Logger) int {
	flags := flag.NewFlagSet("server", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	healthcheck := flags.Bool("healthcheck", false, "probe the running server and exit")
	if err := flags.Parse(args); err != nil {
		logger.Error("invalid arguments", "error", err.Error())
		return 1
	}
	// net.Listen would also accept service names such as "http".
	if _, err := strconv.ParseUint(port, 10, 16); err != nil {
		logger.Error("invalid port", "port", port)
		return 1
	}
	if *healthcheck {
		return probe(ctx, "http://127.0.0.1:"+port+"/healthz", logger)
	}

	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		logger.Error("listen", "error", err.Error())
		return 1
	}
	logger.Info("listening", "address", ln.Addr().String())
	if err := Serve(ctx, ln, handler); err != nil {
		logger.Error("serve", "error", err.Error())
		return 1
	}
	return 0
}

// Main is Run wired to the process: its arguments, PORT, SIGINT and SIGTERM.
func Main(handler http.Handler, logger *slog.Logger) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return Run(ctx, os.Args[1:], cmp.Or(os.Getenv("PORT"), defaultPort), handler, logger)
}

// probe checks liveness only: a dependency outage must not get the container
// marked unhealthy and dropped from the gateway.
func probe(ctx context.Context, url string, logger *slog.Logger) int {
	ctx, cancel := context.WithTimeout(ctx, healthcheckTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err == nil {
		var res *http.Response
		if res, err = http.DefaultClient.Do(req); err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return 0
			}
			err = errors.New(res.Status)
		}
	}
	logger.Error("healthcheck failed", "error", err.Error())
	return 1
}
