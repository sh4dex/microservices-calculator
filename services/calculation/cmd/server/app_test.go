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
	t.Run("is alive and ready without any dependency", func(t *testing.T) {
		for _, path := range []string{"/healthz", "/readyz"} {
			t.Run(path, func(t *testing.T) {
				app := newApp(quiet)

				res := get(app, path)

				if res.Code != 200 {
					t.Errorf("got %d %s", res.Code, res.Body)
				}
			})
		}
	})
}
