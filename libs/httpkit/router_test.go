package httpkit_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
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

func init() { gin.SetMode(gin.TestMode) }

func newRouter() *gin.Engine {
	return httpkit.NewRouter(slog.New(slog.NewJSONHandler(io.Discard, nil)))
}

func do(r http.Handler, method, path, body string, header map[string]string) *response {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)
	return res
}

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

func TestPanicReturnsEnvelopeIsLoggedAndServerKeepsServing(t *testing.T) {
	var logs bytes.Buffer
	r := httpkit.NewRouter(slog.New(slog.NewJSONHandler(&logs, nil)))
	r.GET("/panic", func(*gin.Context) { panic("secret detail") })
	r.GET("/ok", func(c *gin.Context) { c.Status(204) })
	srv := httptest.NewServer(r)
	defer srv.Close()

	res := do(r, "GET", "/panic", "", map[string]string{"Cookie": "session=s3cr3t"})
	assertError(t, res, 500, "INTERNAL", "Something went wrong")
	if strings.Contains(res.Body.String(), "secret detail") {
		t.Errorf("panic text leaked: %s", res.Body)
	}
	if !strings.Contains(logs.String(), "secret detail") || strings.Contains(logs.String(), "s3cr3t") {
		t.Errorf("log must hold the panic and no cookie: %s", &logs)
	}
	for _, path := range []string{"/panic", "/ok"} {
		got, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatalf("server stopped serving: %v", err)
		}
		got.Body.Close()
	}
}

func TestUnknownRouteAndMethod(t *testing.T) {
	r := newRouter()
	r.GET("/x", func(c *gin.Context) {})
	assertError(t, do(r, "GET", "/nope", "", nil), 404, "NOT_FOUND", "")
	assertError(t, do(r, "DELETE", "/x", "", nil), 405, "METHOD_NOT_ALLOWED", "")
}

func TestRequestID(t *testing.T) {
	r := newRouter()
	generated := regexp.MustCompile(`^[0-9a-f]{32}$`)
	for name, tc := range map[string]struct {
		in    string
		reuse bool
	}{
		"reused":           {"abc-123_X.y", true},
		"missing":          {"", false},
		"too long":         {strings.Repeat("a", 129), false},
		"unsafe character": {"a b\"c", false},
	} {
		t.Run(name, func(t *testing.T) {
			res := do(r, "GET", "/nope", "", map[string]string{"X-Request-ID": tc.in})
			got := assertError(t, res, 404, "NOT_FOUND", "").RequestID
			if tc.reuse && got != tc.in {
				t.Errorf("id = %q, want %q", got, tc.in)
			}
			if !tc.reuse && !generated.MatchString(got) {
				t.Errorf("id = %q, want a generated one", got)
			}
		})
	}
}

func TestAccessLogIsJSONWithRequestID(t *testing.T) {
	var logs bytes.Buffer
	r := httpkit.NewRouter(slog.New(slog.NewJSONHandler(&logs, nil)))
	do(r, "GET", "/nope", "", map[string]string{"X-Request-ID": "req-1"})
	var line map[string]any
	if err := json.Unmarshal(logs.Bytes(), &line); err != nil {
		t.Fatalf("log is not one JSON line: %q", &logs)
	}
	if line["requestId"] != "req-1" || line["method"] != "GET" || line["path"] != "/nope" || line["status"] != float64(404) {
		t.Errorf("log = %v", line)
	}
}
