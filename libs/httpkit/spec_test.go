package httpkit_test

import (
	"testing"

	"github.com/sh4dex/microservices-calculator/libs/httpkit"
)

func TestRegisterSpec(t *testing.T) {
	t.Run("serves the document as YAML", func(t *testing.T) {
		r := newRouter()
		httpkit.RegisterSpec(r, []byte("openapi: 3.0.3\n"))

		res := do(r, "GET", "/openapi.yaml", "", nil)

		if res.Code != 200 || res.Body.String() != "openapi: 3.0.3\n" || res.Header().Get("Content-Type") != "application/yaml" {
			t.Errorf("got %d %q %q", res.Code, res.Header().Get("Content-Type"), res.Body)
		}
	})
}
