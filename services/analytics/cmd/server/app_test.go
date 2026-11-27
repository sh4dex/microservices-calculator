package main

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"
)

var quiet = slog.New(slog.NewJSONHandler(io.Discard, nil))

func TestUnreachableDependencyIsAliveButNotReady(t *testing.T) {
	app, closeApp, err := newApp("postgres://u:p@127.0.0.1:1/db", quiet)
	if err != nil {
		t.Fatal(err)
	}
	defer closeApp()
	for path, want := range map[string]int{"/healthz": 200, "/readyz": 503} {
		res := httptest.NewRecorder()
		app.ServeHTTP(res, httptest.NewRequest("GET", path, nil))
		if res.Code != want {
			t.Errorf("%s = %d, want %d: %s", path, res.Code, want, res.Body)
		}
	}
}

func TestMissingOrInvalidDATABASE_URLFailsAtStartup(t *testing.T) {
	for _, url := range []string{"", "http://wrong-scheme", "::not a url"} {
		if _, _, err := newApp(url, quiet); err == nil {
			t.Errorf("newApp(%q) accepted", url)
		}
	}
}
