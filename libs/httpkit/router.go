package httpkit

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
)

const requestIDHeader = "X-Request-ID"

// An incoming id is echoed into logs and responses, so only a safe shape is reused.
var safeRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

/*
NewRouter returns the engine every service starts from: request id, JSON
access log, panic recovery and the error envelope for unknown routes.
*/
func NewRouter(logger *slog.Logger) *gin.Engine {
	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.Use(requestID, accessLog(logger), recovery(logger))
	r.NoRoute(func(c *gin.Context) {
		WriteError(c, &Error{Code: codeNotFound, Message: "Resource not found"})
	})
	r.NoMethod(func(c *gin.Context) {
		WriteError(c, &Error{Code: codeMethodNotAllowed, Message: "Method not allowed"})
	})
	return r
}

func requestID(c *gin.Context) {
	id := c.GetHeader(requestIDHeader)
	if !safeRequestID.MatchString(id) {
		var b [16]byte
		rand.Read(b[:]) // never fails since Go 1.24
		id = hex.EncodeToString(b[:])
	}
	c.Header(requestIDHeader, id)
}

func accessLog(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		attrs := []any{
			"requestId", c.Writer.Header().Get(requestIDHeader),
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"durationMs", time.Since(start).Milliseconds(),
		}
		if len(c.Errors) > 0 {
			attrs = append(attrs, "error", c.Errors.String())
		}
		logger.Info("request", attrs...)
	}
}

/*
recovery is the last-resort safety net. Gin's own writer is discarded because
it dumps request headers, which include the session cookie.
*/
func recovery(logger *slog.Logger) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered any) {
		logger.Error("panic",
			"requestId", c.Writer.Header().Get(requestIDHeader),
			"panic", fmt.Sprint(recovered),
			"stack", string(debug.Stack()))
		if c.Writer.Written() {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		WriteError(c, fmt.Errorf("panic: %v", recovered))
	})
}
