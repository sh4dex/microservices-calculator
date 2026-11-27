package httpkit_test

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
)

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

func TestDecodeJSONAcceptsValidBody(t *testing.T) {
	for _, contentType := range []string{"application/json", "application/json; charset=utf-8"} {
		res := do(decodeRouter(), "POST", "/x", `{"expression":"1+1"}`+"\n", map[string]string{"Content-Type": contentType})
		if res.Code != 200 || res.Body.String() != "1+1" {
			t.Errorf("%s: got %d %q", contentType, res.Code, res.Body)
		}
	}
}

func TestDecodeJSONRejects(t *testing.T) {
	huge := `{"expression":"` + strings.Repeat("1", 1<<20) + `"}`
	for name, tc := range map[string]struct {
		contentType, body, code string
		status                  int
	}{
		"empty body":         {"application/json", ``, "INVALID_JSON", 400},
		"malformed":          {"application/json", `{"expression":`, "INVALID_JSON", 400},
		"not json":           {"application/json", `cheese`, "INVALID_JSON", 400},
		"two documents":      {"application/json", `{}{}`, "INVALID_JSON", 400},
		"trailing garbage":   {"application/json", `{} x`, "INVALID_JSON", 400},
		"null":               {"application/json", `null`, "INVALID_JSON", 400},
		"array":              {"application/json", `[]`, "INVALID_JSON", 400},
		"unknown field":      {"application/json", `{"expression":"1","x":1}`, "INVALID_FIELD", 400},
		"wrong type":         {"application/json", `{"expression":5}`, "INVALID_FIELD", 400},
		"too large":          {"application/json", huge, "PAYLOAD_TOO_LARGE", 413},
		"too large trailing": {"application/json", `{}` + strings.Repeat(" ", 1<<20), "PAYLOAD_TOO_LARGE", 413},
		"no content type":    {"", `{}`, "UNSUPPORTED_MEDIA_TYPE", 415},
		"wrong content type": {"text/plain", `{}`, "UNSUPPORTED_MEDIA_TYPE", 415},
	} {
		t.Run(name, func(t *testing.T) {
			res := do(decodeRouter(), "POST", "/x", tc.body, map[string]string{"Content-Type": tc.contentType})
			assertError(t, res, tc.status, tc.code, "")
		})
	}
}
