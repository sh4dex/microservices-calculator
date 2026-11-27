package http_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sh4dex/microservices-calculator/libs/httpkit/spectest"
	spec "github.com/sh4dex/microservices-calculator/services/calculation"
)

// Every answer the handlers give must be one the OpenAPI document describes.
func TestMatchesSpec(t *testing.T) {
	for name, tc := range map[string]struct {
		method, path string
		res          *httptest.ResponseRecorder
	}{
		"a result":             {"POST", "/api/calculations", post(`{"expression":"1+1"}`)},
		"a syntax error":       {"POST", "/api/calculations", post(`{"expression":"5**3"}`)},
		"a maths error":        {"POST", "/api/calculations", post(`{"expression":"5/0"}`)},
		"a wrong content type": {"POST", "/api/calculations", send("text/plain", `1`)},
		"a large body":         {"POST", "/api/calculations", post(`{"expression":"` + strings.Repeat("1", 1<<20) + `"}`)},
	} {
		t.Run(name, func(t *testing.T) {
			if err := spectest.Check(spec.OpenAPI, tc.method, tc.path, tc.res); err != nil {
				t.Errorf("%d %s: %v", tc.res.Code, tc.res.Body, err)
			}
		})
	}
}
