// Package http exposes the calculation use case over HTTP.
package http

import (
	"net/http"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
	"github.com/sh4dex/microservices-calculator/services/calculation/internal/service"
)

// maxExpression bounds the work and the recursion one request can cause. It
// leaves room to continue from the longest result.
const maxExpression = 1100

// Register adds the calculation routes.
func Register(router gin.IRoutes, calculator *service.Calculator) {
	router.POST("/api/calculations", func(c *gin.Context) { create(c, calculator) })
}

func create(c *gin.Context, calculator *service.Calculator) {
	var request struct {
		Expression *string `json:"expression"`
	}
	if err := httpkit.DecodeJSON(c, &request); err != nil {
		httpkit.WriteError(c, err)
		return
	}
	switch {
	case request.Expression == nil:
		invalidField(c, `"expression" is required`)
		return
	case utf8.RuneCountInString(*request.Expression) > maxExpression:
		invalidField(c, `"expression" is longer than 1100 characters`)
		return
	}
	// The gateway sets this header from the session cookie.
	calculation, err := calculator.Calculate(c.Request.Context(), c.GetHeader("X-Session-ID"), *request.Expression)
	if err != nil {
		httpkit.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, calculation)
}

func invalidField(c *gin.Context, message string) {
	httpkit.WriteError(c, &httpkit.Error{Code: "INVALID_FIELD", Message: message})
}
