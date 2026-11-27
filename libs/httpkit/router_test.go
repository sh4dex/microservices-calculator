package httpkit_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
)

// loggedRouter returns a router with a /panic and an /ok route, and its log.
func loggedRouter() (*gin.Engine, *bytes.Buffer) {
	logs := &bytes.Buffer{}
	r := httpkit.NewRouter(slog.New(slog.NewJSONHandler(logs, nil)))
	r.GET("/panic", func(*gin.Context) { panic("secret detail") })
	r.GET("/ok", func(c *gin.Context) { c.Status(204) })
	return r, logs
}

func TestNewRouter(t *testing.T) {
	t.Run("panic recovery", func(t *testing.T) {
		t.Run("answers 500 without the panic text", func(t *testing.T) {
			r, _ := loggedRouter()

			res := do(r, "GET", "/panic", "", nil)

			assertError(t, res, 500, "INTERNAL", "Something went wrong")
			if strings.Contains(res.Body.String(), "secret detail") {
				t.Errorf("panic text leaked: %s", res.Body)
			}
		})

		t.Run("logs the panic but not the cookie", func(t *testing.T) {
			r, logs := loggedRouter()

			do(r, "GET", "/panic", "", map[string]string{"Cookie": "session=s3cr3t"})

			if !strings.Contains(logs.String(), "secret detail") || strings.Contains(logs.String(), "s3cr3t") {
				t.Errorf("log must hold the panic and no cookie: %s", logs)
			}
		})

		t.Run("keeps serving", func(t *testing.T) {
			r, _ := loggedRouter()
			srv := httptest.NewServer(r)
			defer srv.Close()

			for _, path := range []string{"/panic", "/ok"} {
				res, err := http.Get(srv.URL + path)
				if err != nil {
					t.Fatalf("server stopped serving: %v", err)
				}
				res.Body.Close()
			}
		})
	})

	t.Run("unmatched requests", func(t *testing.T) {
		for name, tc := range map[string]struct {
			method, path, code string
			status             int
		}{
			"unknown route":      {"GET", "/nope", "NOT_FOUND", 404},
			"method not allowed": {"DELETE", "/ok", "METHOD_NOT_ALLOWED", 405},
		} {
			t.Run(name, func(t *testing.T) {
				r, _ := loggedRouter()

				res := do(r, tc.method, tc.path, "", nil)

				assertError(t, res, tc.status, tc.code, "")
			})
		}
	})

	t.Run("request id", func(t *testing.T) {
		requestID := func(t *testing.T, incoming string) string {
			t.Helper()
			res := do(newRouter(), "GET", "/nope", "", map[string]string{"X-Request-ID": incoming})
			return assertError(t, res, 404, "NOT_FOUND", "").RequestID
		}

		t.Run("reuses a safe incoming id", func(t *testing.T) {
			got := requestID(t, "abc-123_X.y")

			if got != "abc-123_X.y" {
				t.Errorf("id = %q", got)
			}
		})

		t.Run("generates an id", func(t *testing.T) {
			generated := regexp.MustCompile(`^[0-9a-f]{32}$`)
			for name, incoming := range map[string]string{
				"missing":          "",
				"too long":         strings.Repeat("a", 129),
				"unsafe character": "a b\"c",
			} {
				t.Run(name, func(t *testing.T) {
					got := requestID(t, incoming)

					if !generated.MatchString(got) {
						t.Errorf("id = %q, want a generated one", got)
					}
				})
			}
		})
	})

	t.Run("access log is one JSON line describing the request", func(t *testing.T) {
		r, logs := loggedRouter()

		do(r, "GET", "/nope", "", map[string]string{"X-Request-ID": "req-1"})

		var line map[string]any
		if err := json.Unmarshal(logs.Bytes(), &line); err != nil {
			t.Fatalf("log is not one JSON line: %q", logs)
		}
		if line["requestId"] != "req-1" || line["method"] != "GET" || line["path"] != "/nope" || line["status"] != float64(404) {
			t.Errorf("log = %v", line)
		}
	})
}
