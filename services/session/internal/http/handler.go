// Package http exposes the session use cases over HTTP.
package http

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
)

const (
	cookieName = "session"
	// sessionHeader is how the gateway tells the other services who is calling.
	sessionHeader = "X-Session-ID"
)

// Sessions opens sessions and keeps live ones alive.
type Sessions interface {
	Create(ctx context.Context) (string, error)
	Refresh(ctx context.Context, id string) (bool, error)
}

// Register adds the session routes. The gateway must not publish /auth.
func Register(router gin.IRoutes, sessions Sessions) {
	router.POST("/api/sessions", create(sessions))
	router.GET("/auth", authorize(sessions))
}

func create(sessions Sessions) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := sessions.Create(c.Request.Context())
		if err != nil {
			unavailable(c, err)
			return
		}
		// No Max-Age or Expires: the cookie ends with the browser session.
		http.SetCookie(c.Writer, &http.Cookie{
			Name:     cookieName,
			Value:    id,
			Path:     "/",
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteStrictMode,
		})
		c.Status(http.StatusCreated)
	}
}

// authorize answers the gateway's ForwardAuth. Only the cookie identifies the
// caller: a session header sent by the client is never read.
func authorize(sessions Sessions) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, _ := c.Cookie(cookieName) // an absent cookie is an empty, unknown id
		live, err := sessions.Refresh(c.Request.Context(), id)
		switch {
		case err != nil:
			unavailable(c, err)
		case !live:
			httpkit.WriteError(c, &httpkit.Error{Code: "SESSION_EXPIRED", Message: "Your session has expired"})
		default:
			c.Header(sessionHeader, id)
			c.Status(http.StatusOK)
		}
	}
}

// unavailable reports a store failure. The cause only reaches the log.
func unavailable(c *gin.Context, cause error) {
	down := &httpkit.Error{Code: "DEPENDENCY_UNAVAILABLE", Message: "A dependency is unavailable"}
	httpkit.WriteError(c, fmt.Errorf("%w: %v", down, cause))
}
