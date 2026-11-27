package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const targets = "analytics=http://127.0.0.1:1"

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
				app, err := newApp("postgres://u:p@127.0.0.1:1/db", "redis://127.0.0.1:1", targets, quiet)
				if err != nil {
					t.Fatal(err)
				}
				defer app.close()

				res := get(app.handler, tc.path)

				if res.Code != tc.want {
					t.Errorf("got %d, want %d: %s", res.Code, tc.want, res.Body)
				}
			})
		}
	})

	t.Run("rejects a missing or invalid STATUS_TARGETS", func(t *testing.T) {
		if _, err := newApp("postgres://u:p@127.0.0.1:1/db", "redis://127.0.0.1:1", "", quiet); err == nil {
			t.Error("accepted")
		}
	})

	t.Run("rejects a missing or invalid URL", func(t *testing.T) {
		for name, url := range map[string]string{
			"missing":      "",
			"wrong scheme": "http://wrong-scheme",
			"not a URL":    "::not a url",
		} {
			t.Run(name, func(t *testing.T) {
				_, databaseErr := newApp(url, "redis://127.0.0.1:1", targets, quiet)
				_, eventsErr := newApp("postgres://u:p@127.0.0.1:1/db", url, targets, quiet)

				if databaseErr == nil || eventsErr == nil {
					t.Errorf("newApp(%q) accepted: %v, %v", url, databaseErr, eventsErr)
				}
			})
		}
	})
}

func TestServesItsSpec(t *testing.T) {
	app, err := newApp("postgres://u:p@127.0.0.1:1/db", "redis://127.0.0.1:1", targets, quiet)
	if err != nil {
		t.Fatal(err)
	}
	defer app.close()

	res := get(app.handler, "/openapi.yaml")

	if res.Code != 200 || !strings.Contains(res.Body.String(), "title: Analytics Service API") {
		t.Errorf("got %d %s", res.Code, res.Body)
	}
}
