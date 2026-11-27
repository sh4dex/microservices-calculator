package http

import (
	"context"
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/status"
)

//go:embed docs.html
var docsPage []byte

// Status reports which services are ready.
type Status interface {
	Check(ctx context.Context) status.Report
}

// RegisterDocs adds the API documentation and the system status.
func RegisterDocs(router gin.IRoutes, system Status) {
	router.GET("/docs", func(c *gin.Context) { c.Data(http.StatusOK, "text/html; charset=utf-8", docsPage) })
	// Always 200: the report is the answer, also when something is down.
	router.GET("/api/status", func(c *gin.Context) { c.JSON(http.StatusOK, system.Check(c.Request.Context())) })
}
