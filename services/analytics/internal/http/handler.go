// Package http exposes the analytics queries over HTTP.
package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/service"
)

const queryTimeout = 2 * time.Second

// Register adds the analytics routes.
func Register(router gin.IRoutes, analytics *service.Analytics) {
	router.GET("/api/analytics/summary", query(func(ctx context.Context, _ *gin.Context) (any, error) {
		return analytics.Summary(ctx)
	}))
	router.GET("/api/analytics/operations/:name", query(func(ctx context.Context, c *gin.Context) (any, error) {
		return analytics.Operation(ctx, c.Param("name"))
	}))
}

// query answers what read returns, within a deadline.
func query(read func(context.Context, *gin.Context) (any, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
		defer cancel()
		answer, err := read(ctx, c)
		switch {
		case errors.Is(err, service.ErrUnknownOperator):
			httpkit.WriteError(c, &httpkit.Error{Code: "NOT_FOUND", Message: "Unknown operator"})
		case err != nil:
			down := &httpkit.Error{Code: "DEPENDENCY_UNAVAILABLE", Message: "A dependency is unavailable"}
			httpkit.WriteError(c, fmt.Errorf("%w: %v", down, err))
		default:
			c.JSON(http.StatusOK, answer)
		}
	}
}
