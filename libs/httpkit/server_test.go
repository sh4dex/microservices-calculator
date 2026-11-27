package httpkit_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sh4dex/microservices-calculator/libs/httpkit"
)

func run(t *testing.T, args []string, port string) int {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return httpkit.Run(ctx, args, port, http.NotFoundHandler(), quiet)
}

// listen holds a port open until the test ends.
func listen(t *testing.T, address string) (net.Listener, string) {
	t.Helper()
	ln, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	return ln, port
}

func TestNewServer(t *testing.T) {
	t.Run("sets every timeout", func(t *testing.T) {
		s := httpkit.NewServer(http.NotFoundHandler())

		if s.ReadHeaderTimeout <= 0 || s.ReadTimeout <= 0 || s.WriteTimeout <= 0 || s.IdleTimeout <= 0 {
			t.Errorf("missing timeout: %v %v %v %v", s.ReadHeaderTimeout, s.ReadTimeout, s.WriteTimeout, s.IdleTimeout)
		}
	})
}

func TestServe(t *testing.T) {
	t.Run("finishes in-flight requests before shutting down", func(t *testing.T) {
		ln, _ := listen(t, "127.0.0.1:0")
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
	})
}

func TestRun(t *testing.T) {
	t.Run("healthcheck flag", func(t *testing.T) {
		for name, tc := range map[string]struct {
			handler http.HandlerFunc
			want    int
		}{
			"exits 0 when healthz answers 200": {func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/healthz" {
					w.WriteHeader(404)
				}
			}, 0},
			"exits 1 when healthz answers 500": {func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) }, 1},
			"exits 1 when healthz hangs":       {func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, 1},
		} {
			t.Run(name, func(t *testing.T) {
				srv := httptest.NewServer(tc.handler)
				defer srv.Close()
				_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())

				got := run(t, []string{"-healthcheck"}, port)

				if got != tc.want {
					t.Errorf("exit = %d, want %d", got, tc.want)
				}
			})
		}

		t.Run("exits 1 when nothing listens", func(t *testing.T) {
			ln, port := listen(t, "127.0.0.1:0")
			ln.Close()

			got := run(t, []string{"-healthcheck"}, port)

			if got != 1 {
				t.Errorf("exit = %d, want 1", got)
			}
		})
	})

	t.Run("exits 1 when it cannot start", func(t *testing.T) {
		_, busyPort := listen(t, ":0")
		for name, tc := range map[string]struct {
			args []string
			port string
		}{
			"bad port":     {nil, "http"},
			"port in use":  {nil, busyPort},
			"unknown flag": {[]string{"-nope"}, "0"},
		} {
			t.Run(name, func(t *testing.T) {
				got := run(t, tc.args, tc.port)

				if got != 1 {
					t.Errorf("exit = %d, want 1", got)
				}
			})
		}
	})

	t.Run("exits 0 when cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		got := httpkit.Run(ctx, nil, "0", http.NotFoundHandler(), quiet)

		if got != 0 {
			t.Errorf("exit = %d, want 0", got)
		}
	})
}
