package main

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpoints(t *testing.T) {
	app := newApp(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	for _, path := range []string{"/healthz", "/readyz"} {
		res := httptest.NewRecorder()
		app.ServeHTTP(res, httptest.NewRequest("GET", path, nil))
		if res.Code != 200 {
			t.Errorf("%s = %d %s", path, res.Code, res.Body)
		}
	}
}
