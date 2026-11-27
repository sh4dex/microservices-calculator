package httpkit

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterSpec serves the service's OpenAPI document at /openapi.yaml.
func RegisterSpec(r gin.IRoutes, spec []byte) {
	r.GET("/openapi.yaml", func(c *gin.Context) { c.Data(http.StatusOK, "application/yaml", spec) })
}
