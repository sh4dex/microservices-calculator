package httpkit_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sh4dex/microservices-calculator/libs/httpkit"
)

var quiet = slog.New(slog.NewJSONHandler(io.Discard, nil))

func TestNewServerSetsTimeouts(t *testing.T) {
	s := httpkit.NewServer(http.NotFoundHandler())
	if s.ReadHeaderTimeout <= 0 || s.ReadTimeout <= 0 || s.WriteTimeout <= 0 || s.IdleTimeout <= 0 {
		t.Errorf("missing timeout: %v %v %v %v", s.ReadHeaderTimeout, s.ReadTimeout, s.WriteTimeout, s.IdleTimeout)
	}
}

func TestServeFinishesInFlightRequestsOnShutdown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	started, release := make(chan struct{}), make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		w.WriteHeader(204)
	})
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- httpkit.Serve(ctx, ln, handler) }()

	status := make(chan int, 1)
	go func() {
		res, err := http.Get("http://" + ln.Addr().String())
		if err != nil {
			status <- 0
			return
		}
		res.Body.Close()
		status <- res.StatusCode
	}()

	<-started
	cancel()
	select {
	case err := <-served:
		t.Fatalf("returned with a request in flight: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	if got := <-status; got != 204 {
		t.Errorf("in-flight request got %d", got)
	}
	if err := <-served; err != nil {
		t.Errorf("Serve = %v, want nil", err)
	}
}

func TestHealthcheckFlagExitCode(t *testing.T) {
	for name, tc := range map[string]struct {
		handler http.HandlerFunc
		want    int
	}{
		"healthy": {func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/healthz" {
				w.WriteHeader(404)
			}
		}, 0},
		"unhealthy": {func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) }, 1},
		"hanging":   {func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, 1},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()
			_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
			if got := run(t, []string{"-healthcheck"}, port); got != tc.want {
				t.Errorf("exit = %d, want %d", got, tc.want)
			}
		})
	}
	t.Run("nothing listening", func(t *testing.T) {
		ln, _ := net.Listen("tcp", "127.0.0.1:0")
		_, port, _ := net.SplitHostPort(ln.Addr().String())
		ln.Close()
		if got := run(t, []string{"-healthcheck"}, port); got != 1 {
			t.Errorf("exit = %d, want 1", got)
		}
	})
}

func TestRunFailsFast(t *testing.T) {
	busy, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	_, busyPort, _ := net.SplitHostPort(busy.Addr().String())

	for name, tc := range map[string]struct {
		args []string
		port string
	}{
		"bad port":     {nil, "http"},
		"port in use":  {nil, busyPort},
		"unknown flag": {[]string{"-nope"}, "0"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := run(t, tc.args, tc.port); got != 1 {
				t.Errorf("exit = %d, want 1", got)
			}
		})
	}
}

func TestRunExitsCleanlyWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := httpkit.Run(ctx, nil, "0", http.NotFoundHandler(), quiet); got != 0 {
		t.Errorf("exit = %d, want 0", got)
	}
}

func run(t *testing.T, args []string, port string) int {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return httpkit.Run(ctx, args, port, http.NotFoundHandler(), quiet)
}
