package http_test

import (
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/sh4dex/microservices-calculator/libs/httpkit/spectest"
	spec "github.com/sh4dex/microservices-calculator/services/analytics"
)

// Every answer the handlers give must be one the OpenAPI document describes.
func TestMatchesSpec(t *testing.T) {
	up, down := fakeStore{}, fakeStore{err: errors.New("down")}
	for name, tc := range map[string]struct {
		method, path string
		res          *httptest.ResponseRecorder
	}{
		"a summary":         {"GET", "/api/analytics/summary", get(up, "/api/analytics/summary")},
		"a failed summary":  {"GET", "/api/analytics/summary", get(down, "/api/analytics/summary")},
		"one operator":      {"GET", "/api/analytics/operations/minus", get(up, "/api/analytics/operations/minus")},
		"a failed operator": {"GET", "/api/analytics/operations/minus", get(down, "/api/analytics/operations/minus")},
	} {
		t.Run(name, func(t *testing.T) {
			if err := spectest.Check(spec.OpenAPI, tc.method, tc.path, tc.res); err != nil {
				t.Errorf("%d %s: %v", tc.res.Code, tc.res.Body, err)
			}
		})
	}
}
