// Package httpkit holds the HTTP plumbing shared by the services.
package httpkit

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Codes raised by httpkit itself. Services raise their own through CodedError.
const (
	codeInvalidJSON          = "INVALID_JSON"
	codeInvalidField         = "INVALID_FIELD"
	codeNotFound             = "NOT_FOUND"
	codeMethodNotAllowed     = "METHOD_NOT_ALLOWED"
	codePayloadTooLarge      = "PAYLOAD_TOO_LARGE"
	codeUnsupportedMediaType = "UNSUPPORTED_MEDIA_TYPE"
	codeInternal             = "INTERNAL"
	codeDependencyDown       = "DEPENDENCY_UNAVAILABLE"
)

// statuses is the only place an error code becomes an HTTP status. A code missing here answers 500.
var statuses = map[string]int{
	codeInvalidJSON:          http.StatusBadRequest,
	codeInvalidField:         http.StatusBadRequest,
	"UNEXPECTED_TOKEN":       http.StatusBadRequest,
	"UNBALANCED_PARENS":      http.StatusBadRequest,
	"NESTING_TOO_DEEP":       http.StatusBadRequest,
	"INCOMPLETE_EXPRESSION":  http.StatusBadRequest,
	"SESSION_EXPIRED":        http.StatusUnauthorized,
	codeNotFound:             http.StatusNotFound,
	codeMethodNotAllowed:     http.StatusMethodNotAllowed,
	codePayloadTooLarge:      http.StatusRequestEntityTooLarge,
	codeUnsupportedMediaType: http.StatusUnsupportedMediaType,
	"DIVISION_BY_ZERO":       http.StatusUnprocessableEntity,
	"UNDEFINED_RESULT":       http.StatusUnprocessableEntity,
	"NEGATIVE_SQRT":          http.StatusUnprocessableEntity,
	"RESULT_TOO_LARGE":       http.StatusUnprocessableEntity,
	codeDependencyDown:       http.StatusServiceUnavailable,
}

// CodedError is an error that is safe to show to the client. Domain errors
// implement it without importing this package. A position is optional, given
// by an ErrorPosition() (int, bool) method.
type CodedError interface {
	error
	ErrorCode() string
}

// Error is the CodedError for failures detected at the HTTP layer.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string     { return e.Message }
func (e *Error) ErrorCode() string { return e.Code }

type errorBody struct {
	Error struct {
		Code     string `json:"code"`
		Message  string `json:"message"`
		Position *int   `json:"position,omitempty"`
	} `json:"error"`
	RequestID string `json:"requestId"`
}

// WriteError aborts the request with the error envelope. Anything that is not a
// known CodedError is reported as INTERNAL; its text only reaches the log.
func WriteError(c *gin.Context, err error) {
	body := errorBody{RequestID: c.Writer.Header().Get(requestIDHeader)}
	body.Error.Code, body.Error.Message = codeInternal, "Something went wrong"
	status := http.StatusInternalServerError

	var coded CodedError
	if errors.As(err, &coded) {
		if s, known := statuses[coded.ErrorCode()]; known {
			status = s
			body.Error.Code, body.Error.Message = coded.ErrorCode(), coded.Error()
			var positioned interface{ ErrorPosition() (int, bool) }
			if errors.As(err, &positioned) {
				if pos, ok := positioned.ErrorPosition(); ok {
					body.Error.Position = &pos
				}
			}
		}
	}
	_ = c.Error(err) // picked up by the access log
	c.AbortWithStatusJSON(status, body)
}

// Unavailable reports that a dependency failed. The cause only reaches the log.
func Unavailable(c *gin.Context, cause error) {
	down := &Error{Code: codeDependencyDown, Message: "A dependency is unavailable"}
	WriteError(c, fmt.Errorf("%w: %v", down, cause))
}
