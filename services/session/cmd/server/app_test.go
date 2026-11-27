package main

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

var quiet = slog.New(slog.NewJSONHandler(io.Discard, nil))

func get(app http.Handler, path string) *httptest.ResponseRecorder {
	res := httptest.NewRecorder()
	app.ServeHTTP(res, httptest.NewRequest("GET", path, nil))
	return res
}

func TestNewApp(t *testing.T) {
	t.Run("with an unreachable dependency", func(t *testing.T) {
		for name, tc := range map[string]struct {
			path string
			want int
		}{
			"is alive":     {"/healthz", 200},
			"is not ready": {"/readyz", 503},
		} {
			t.Run(name, func(t *testing.T) {
				app, closeApp, err := newApp("redis://127.0.0.1:1", quiet)
				if err != nil {
					t.Fatal(err)
				}
				defer closeApp()

				res := get(app, tc.path)

				if res.Code != tc.want {
					t.Errorf("got %d, want %d: %s", res.Code, tc.want, res.Body)
				}
			})
		}
	})

	t.Run("answers 503 to a new session", func(t *testing.T) {
		// Accepts connections and never replies, like a Redis that hangs.
		silent, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = silent.Close() })

		for name, url := range map[string]string{
			"when Redis is unreachable": "redis://127.0.0.1:1",
			"when Redis does not reply": "redis://" + silent.Addr().String(),
		} {
			t.Run(name, func(t *testing.T) {
				app, closeApp, err := newApp(url, quiet)
				if err != nil {
					t.Fatal(err)
				}
				defer closeApp()
				res := httptest.NewRecorder()
				start := time.Now()

				app.ServeHTTP(res, httptest.NewRequest("POST", "/api/sessions", nil))

				// The web app gives up after 5 s, so the answer must come first.
				if took := time.Since(start); res.Code != 503 || took > 4*time.Second ||
					!strings.Contains(res.Body.String(), `"code":"DEPENDENCY_UNAVAILABLE"`) {
					t.Errorf("got %d after %v: %s", res.Code, took, res.Body)
				}
			})
		}
	})

	t.Run("rejects a missing or invalid REDIS_URL", func(t *testing.T) {
		for name, url := range map[string]string{
			"missing":      "",
			"wrong scheme": "http://wrong-scheme",
			"not a URL":    "::not a url",
		} {
			t.Run(name, func(t *testing.T) {
				_, _, err := newApp(url, quiet)

				if err == nil {
					t.Errorf("newApp(%q) accepted", url)
				}
			})
		}
	})
}

func TestServesItsSpec(t *testing.T) {
	app, closeApp, err := newApp("redis://127.0.0.1:1", quiet)
	if err != nil {
		t.Fatal(err)
	}
	defer closeApp()

	res := get(app, "/openapi.yaml")

	if res.Code != 200 || !strings.Contains(res.Body.String(), "title: Session Service API") {
		t.Errorf("got %d %s", res.Code, res.Body)
	}
}
