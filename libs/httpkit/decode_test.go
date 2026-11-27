package httpkit_test

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
)

// decodeRouter echoes the decoded expression, or answers the decoding error.
func decodeRouter() *gin.Engine {
	r := newRouter()
	r.POST("/x", func(c *gin.Context) {
		var in struct {
			Expression string `json:"expression"`
		}
		if err := httpkit.DecodeJSON(c, &in); err != nil {
			httpkit.WriteError(c, err)
			return
		}
		c.String(200, in.Expression)
	})
	return r
}

func postJSON(contentType, body string) *response {
	return do(decodeRouter(), "POST", "/x", body, map[string]string{"Content-Type": contentType})
}

func TestDecodeJSON(t *testing.T) {
	t.Run("accepts a JSON content type", func(t *testing.T) {
		for _, contentType := range []string{"application/json", "application/json; charset=utf-8"} {
			t.Run(contentType, func(t *testing.T) {
				res := postJSON(contentType, `{"expression":"1+1"}`+"\n")

				if res.Code != 200 || res.Body.String() != "1+1" {
					t.Errorf("got %d %q", res.Code, res.Body)
				}
			})
		}
	})

	t.Run("rejects a body that is not one JSON object", func(t *testing.T) {
		for name, body := range map[string]string{
			"empty body":       ``,
			"malformed":        `{"expression":`,
			"not json":         `cheese`,
			"two documents":    `{}{}`,
			"trailing garbage": `{} x`,
			"null":             `null`,
			"array":            `[]`,
		} {
			t.Run(name, func(t *testing.T) {
				res := postJSON("application/json", body)

				assertError(t, res, 400, "INVALID_JSON", "")
			})
		}
	})

	t.Run("rejects an unexpected field", func(t *testing.T) {
		for name, body := range map[string]string{
			"unknown field": `{"expression":"1","x":1}`,
			"wrong type":    `{"expression":5}`,
		} {
			t.Run(name, func(t *testing.T) {
				res := postJSON("application/json", body)

				assertError(t, res, 400, "INVALID_FIELD", "")
			})
		}
	})

	t.Run("rejects a body over 1 MB", func(t *testing.T) {
		for name, body := range map[string]string{
			"inside the object": `{"expression":"` + strings.Repeat("1", 1<<20) + `"}`,
			"after the object":  `{}` + strings.Repeat(" ", 1<<20),
		} {
			t.Run(name, func(t *testing.T) {
				res := postJSON("application/json", body)

				assertError(t, res, 413, "PAYLOAD_TOO_LARGE", "")
			})
		}
	})

	t.Run("rejects another content type", func(t *testing.T) {
		for name, contentType := range map[string]string{
			"missing":    "",
			"plain text": "text/plain",
		} {
			t.Run(name, func(t *testing.T) {
				res := postJSON(contentType, `{}`)

				assertError(t, res, 415, "UNSUPPORTED_MEDIA_TYPE", "")
			})
		}
	})
}
