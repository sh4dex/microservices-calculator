package httpkit

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const readyTimeout = time.Second

// Check reports whether a dependency the service cannot work without is reachable.
type Check func(ctx context.Context) error

// RegisterHealth adds /healthz (the process serves) and /readyz (check passes).
// A nil check means the service has no such dependency.
func RegisterHealth(r gin.IRoutes, check Check) {
	ok := func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
	r.GET("/healthz", ok)
	r.GET("/readyz", func(c *gin.Context) {
		if check != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), readyTimeout)
			defer cancel()
			if err := check(ctx); err != nil {
				down := &Error{Code: codeDependencyDown, Message: "A dependency is unavailable"}
				WriteError(c, fmt.Errorf("%w: %v", down, err))
				return
			}
		}
		ok(c)
	})
}
