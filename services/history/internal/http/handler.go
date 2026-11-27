// Package http exposes the history over HTTP.
package http

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
	"github.com/sh4dex/microservices-calculator/services/history/internal/service"
)

// History lists the calculations of a session.
type History interface {
	List(ctx context.Context, session string) ([]service.Entry, error)
}

// Register adds the history routes. The gateway must set X-Session-ID.
func Register(router gin.IRoutes, history History) {
	router.GET("/api/history", func(c *gin.Context) {
		session := c.GetHeader("X-Session-ID")
		if session == "" {
			httpkit.WriteError(c, &httpkit.Error{Code: "SESSION_EXPIRED", Message: "Your session has expired"})
			return
		}
		entries, err := history.List(c.Request.Context(), session)
		if err != nil {
			down := &httpkit.Error{Code: "DEPENDENCY_UNAVAILABLE", Message: "A dependency is unavailable"}
			httpkit.WriteError(c, fmt.Errorf("%w: %v", down, err))
			return
		}
		if entries == nil {
			entries = []service.Entry{} // "[]", not "null"
		}
		c.JSON(http.StatusOK, gin.H{"entries": entries})
	})
}
