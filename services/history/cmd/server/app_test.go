package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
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
				app, _, closeApp, err := newApp("redis://127.0.0.1:1", "redis://127.0.0.1:1", quiet)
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

	t.Run("rejects a missing or invalid Redis URL", func(t *testing.T) {
		for name, url := range map[string]string{
			"missing":      "",
			"wrong scheme": "http://wrong-scheme",
			"not a URL":    "::not a url",
		} {
			t.Run(name, func(t *testing.T) {
				_, _, _, historyErr := newApp(url, "redis://127.0.0.1:1", quiet)
				_, _, _, eventsErr := newApp("redis://127.0.0.1:1", url, quiet)

				if historyErr == nil || eventsErr == nil {
					t.Errorf("newApp(%q) accepted: %v, %v", url, historyErr, eventsErr)
				}
			})
		}
	})
}
