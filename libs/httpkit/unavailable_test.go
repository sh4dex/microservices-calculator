package httpkit_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
)

func TestUnavailable(t *testing.T) {
	t.Run("answers 503 without leaking why", func(t *testing.T) {
		r := newRouter()
		r.GET("/", func(c *gin.Context) { httpkit.Unavailable(c, errors.New("dial redis: password=hunter2")) })

		res := do(r, "GET", "/", "", nil)

		assertError(t, res, 503, "DEPENDENCY_UNAVAILABLE", "A dependency is unavailable")
		if strings.Contains(res.Body.String(), "hunter2") {
			t.Errorf("leaked dependency error: %s", res.Body)
		}
	})
}
