package http_test

import (
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/sh4dex/microservices-calculator/libs/httpkit/spectest"
	spec "github.com/sh4dex/microservices-calculator/services/session"
)

// Every answer the handlers give must be one the OpenAPI document describes.
func TestMatchesSpec(t *testing.T) {
	live, down := fakeSessions{id: "abc123"}, fakeSessions{err: errors.New("down")}
	for name, tc := range map[string]struct {
		method, path string
		res          *httptest.ResponseRecorder
	}{
		"a new session":       {"POST", "/api/sessions", post(live)},
		"an unstored session": {"POST", "/api/sessions", post(down)},
		"a live check":        {"GET", "/auth", authorize(live, map[string]string{"Cookie": "session=abc123"})},
		"an expired check":    {"GET", "/auth", authorize(live, nil)},
		"a failed check":      {"GET", "/auth", authorize(down, map[string]string{"Cookie": "session=abc123"})},
	} {
		t.Run(name, func(t *testing.T) {
			if err := spectest.Check(spec.OpenAPI, tc.method, tc.path, tc.res); err != nil {
				t.Errorf("%d %s: %v", tc.res.Code, tc.res.Body, err)
			}
		})
	}
}
