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

func call(t *testing.T, redisURL, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	app, closeApp, err := newApp(redisURL, quiet)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(closeApp)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	app.ServeHTTP(res, req)
	return res
}

func TestNewApp(t *testing.T) {
	t.Run("is alive and ready without the event store", func(t *testing.T) {
		for _, path := range []string{"/healthz", "/readyz"} {
			t.Run(path, func(t *testing.T) {
				res := call(t, "redis://127.0.0.1:1", http.MethodGet, path, "")

				if res.Code != 200 {
					t.Errorf("got %d %s", res.Code, res.Body)
				}
			})
		}
	})

	t.Run("still calculates", func(t *testing.T) {
		// Accepts connections and never replies, like a Redis that hangs.
		silent, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = silent.Close() })

		for name, url := range map[string]string{
			"when the event store is unreachable": "redis://127.0.0.1:1",
			"when the event store does not reply": "redis://" + silent.Addr().String(),
		} {
			t.Run(name, func(t *testing.T) {
				start := time.Now()

				res := call(t, url, http.MethodPost, "/api/calculations", `{"expression":"1+1"}`)

				if took := time.Since(start); res.Code != 200 || took > 2*time.Second {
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
	res := call(t, "redis://127.0.0.1:1", http.MethodGet, "/openapi.yaml", "")

	if res.Code != 200 || !strings.Contains(res.Body.String(), "title: Calculation Service API") {
		t.Errorf("got %d %s", res.Code, res.Body)
	}
}
