// Package http exposes the session use cases over HTTP.
package http

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
)

// Creator opens a session and returns its id.
type Creator interface {
	Create(ctx context.Context) (string, error)
}

// Register adds the session routes.
func Register(router gin.IRoutes, sessions Creator) {
	router.POST("/api/sessions", func(c *gin.Context) {
		id, err := sessions.Create(c.Request.Context())
		if err != nil {
			// The cause only reaches the log.
			down := &httpkit.Error{Code: "DEPENDENCY_UNAVAILABLE", Message: "A dependency is unavailable"}
			httpkit.WriteError(c, fmt.Errorf("%w: %v", down, err))
			return
		}
		// No Max-Age or Expires: the cookie ends with the browser session.
		http.SetCookie(c.Writer, &http.Cookie{
			Name:     "session",
			Value:    id,
			Path:     "/",
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteStrictMode,
		})
		c.Status(http.StatusCreated)
	})
}
