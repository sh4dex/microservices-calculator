package http_test

import (
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sh4dex/microservices-calculator/libs/httpkit/spectest"
	spec "github.com/sh4dex/microservices-calculator/services/history"
	"github.com/sh4dex/microservices-calculator/services/history/internal/service"
)

// Every answer the handlers give must be one the OpenAPI document describes.
func TestMatchesSpec(t *testing.T) {
	history := fakeHistory{bySession: map[string][]service.Entry{"mine": {{
		ID: "3f2c9a1e-7b4d-4c8a-9e21-5d6f7a8b9c0d", Expression: "1+1", Result: "2", At: time.Now(),
	}}}}
	down := fakeHistory{err: errors.New("down")}
	for name, tc := range map[string]struct {
		method, path string
		res          *httptest.ResponseRecorder
	}{
		"entries":        {"GET", "/api/history", get(history, "mine")},
		"no entries":     {"GET", "/api/history", get(history, "theirs")},
		"no session":     {"GET", "/api/history", get(history, "")},
		"a failed read":  {"GET", "/api/history", get(down, "mine")},
		"a clear":        {"DELETE", "/api/history", call("DELETE", history, "mine")},
		"a failed clear": {"DELETE", "/api/history", call("DELETE", down, "mine")},
	} {
		t.Run(name, func(t *testing.T) {
			if err := spectest.Check(spec.OpenAPI, tc.method, tc.path, tc.res); err != nil {
				t.Errorf("%d %s: %v", tc.res.Code, tc.res.Body, err)
			}
		})
	}
}
