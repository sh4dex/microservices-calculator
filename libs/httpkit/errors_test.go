package httpkit_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
)

// domainError stands in for a service's own error type, which must not import httpkit to be mapped.
type domainError struct{ pos int }

func (domainError) Error() string                { return "Unexpected )" }
func (domainError) ErrorCode() string            { return "UNEXPECTED_TOKEN" }
func (e domainError) ErrorPosition() (int, bool) { return e.pos, true }

func serveError(err error) *response {
	r := newRouter()
	r.GET("/x", func(c *gin.Context) { httpkit.WriteError(c, err) })
	return do(r, "GET", "/x", "", nil)
}

func TestWriteError(t *testing.T) {
	t.Run("answers the status of each known code", func(t *testing.T) {
		for code, status := range map[string]int{
			"INVALID_JSON": 400, "INVALID_FIELD": 400, "UNEXPECTED_TOKEN": 400,
			"UNBALANCED_PARENS": 400, "NESTING_TOO_DEEP": 400, "INCOMPLETE_EXPRESSION": 400,
			"SESSION_EXPIRED": 401, "NOT_FOUND": 404, "METHOD_NOT_ALLOWED": 405,
			"PAYLOAD_TOO_LARGE": 413, "UNSUPPORTED_MEDIA_TYPE": 415,
			"DIVISION_BY_ZERO": 422, "UNDEFINED_RESULT": 422, "NEGATIVE_SQRT": 422, "RESULT_TOO_LARGE": 422,
			"DEPENDENCY_UNAVAILABLE": 503,
		} {
			t.Run(code, func(t *testing.T) {
				err := &httpkit.Error{Code: code, Message: "msg"}

				res := serveError(err)

				assertError(t, res, status, code, "msg")
			})
		}
	})

	t.Run("wrapped domain error", func(t *testing.T) {
		wrapped := fmt.Errorf("parser internals: %w", domainError{pos: 0})

		t.Run("answers its code without the wrapping text", func(t *testing.T) {
			res := serveError(wrapped)

			assertError(t, res, 400, "UNEXPECTED_TOKEN", "Unexpected )")
		})

		t.Run("includes its position, even zero", func(t *testing.T) {
			res := serveError(wrapped)

			body := assertError(t, res, 400, "UNEXPECTED_TOKEN", "")
			if body.Error.Position == nil || *body.Error.Position != 0 {
				t.Errorf("position = %v, want 0", body.Error.Position)
			}
		})
	})

	t.Run("hides internal errors", func(t *testing.T) {
		for name, err := range map[string]error{
			"plain error":   errors.New("redis: password=hunter2"),
			"unknown code":  &httpkit.Error{Code: "NOT_IN_TABLE", Message: "password=hunter2"},
			"internal code": &httpkit.Error{Code: "INTERNAL", Message: "password=hunter2"},
		} {
			t.Run(name, func(t *testing.T) {
				res := serveError(err)

				assertError(t, res, 500, "INTERNAL", "Something went wrong")
				if strings.Contains(res.Body.String(), "hunter2") {
					t.Errorf("leaked internal text: %s", res.Body)
				}
				if strings.Contains(res.Body.String(), "position") {
					t.Errorf("position must be omitted: %s", res.Body)
				}
			})
		}
	})
}
