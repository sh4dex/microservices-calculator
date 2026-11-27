package httpkit_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
)

type response = httptest.ResponseRecorder

type envelope struct {
	Error struct {
		Code     string `json:"code"`
		Message  string `json:"message"`
		Position *int   `json:"position"`
	} `json:"error"`
	RequestID string `json:"requestId"`
}

var quiet = slog.New(slog.NewJSONHandler(io.Discard, nil))

func init() { gin.SetMode(gin.TestMode) }

func newRouter() *gin.Engine { return httpkit.NewRouter(quiet) }

func do(r http.Handler, method, path, body string, header map[string]string) *response {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	return res
}

// assertError checks the status, the code and that the envelope is complete.
// An empty message accepts any non-empty one.
func assertError(t *testing.T, res *response, status int, code, message string) envelope {
	t.Helper()
	var body envelope
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %q", res.Body)
	}
	if res.Code != status || body.Error.Code != code {
		t.Errorf("got %d %q, want %d %q", res.Code, body.Error.Code, status, code)
	}
	if message != "" && body.Error.Message != message {
		t.Errorf("message = %q, want %q", body.Error.Message, message)
	}
	if body.Error.Message == "" || body.RequestID == "" || body.RequestID != res.Header().Get("X-Request-ID") {
		t.Errorf("incomplete envelope: %s (header %q)", res.Body, res.Header().Get("X-Request-ID"))
	}
	return body
}
