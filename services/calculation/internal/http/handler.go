// Package http exposes the calculation use case over HTTP.
package http

import (
	"net/http"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
	"github.com/sh4dex/microservices-calculator/services/calculation/internal/service"
)

// maxExpression bounds the work and the recursion one request can cause.
const maxExpression = 256

// Register adds the calculation routes.
func Register(router gin.IRoutes) {
	router.POST("/api/calculations", create)
}

func create(c *gin.Context) {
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
		invalidField(c, `"expression" is longer than 256 characters`)
		return
	}
	calculation, err := service.Calculate(*request.Expression)
	if err != nil {
		httpkit.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, calculation)
}

func invalidField(c *gin.Context, message string) {
	httpkit.WriteError(c, &httpkit.Error{Code: "INVALID_FIELD", Message: message})
}
