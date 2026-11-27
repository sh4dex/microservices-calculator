package http_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
	api "github.com/sh4dex/microservices-calculator/services/session/internal/http"
)

func init() { gin.SetMode(gin.TestMode) }

type fakeSessions struct {
	id  string // the session Create opens and Refresh knows
	err error
}

func (f fakeSessions) Create(context.Context) (string, error) { return f.id, f.err }

func (f fakeSessions) Refresh(_ context.Context, id string) (bool, error) {
	return f.err == nil && id == f.id, f.err
}

func authorize(sessions api.Sessions, headers map[string]string) *httptest.ResponseRecorder {
	router := httpkit.NewRouter(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	api.Register(router, sessions)
	req := httptest.NewRequest("GET", "/auth", nil)
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func post(sessions api.Sessions) *httptest.ResponseRecorder {
	router := httpkit.NewRouter(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	api.Register(router, sessions)
	res := httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest("POST", "/api/sessions", nil))
	return res
}

func TestCreateSession(t *testing.T) {
	t.Run("on success", func(t *testing.T) {
		created := fakeSessions{id: "abc123"}

		t.Run("answers 201 with an empty body", func(t *testing.T) {
			res := post(created)

			if res.Code != 201 || res.Body.Len() != 0 {
				t.Errorf("got %d %q", res.Code, res.Body)
			}
		})

		// The exact header: it pins every flag and the absence of Max-Age, Expires and Domain.
		t.Run("sets a strict, secure, browser-session cookie", func(t *testing.T) {
			res := post(created)

			got := res.Header().Values("Set-Cookie")
			want := "session=abc123; Path=/; HttpOnly; Secure; SameSite=Strict"
			if len(got) != 1 || got[0] != want {
				t.Errorf("Set-Cookie = %q, want %q", got, want)
			}
		})
	})

	t.Run("when the session cannot be stored", func(t *testing.T) {
		failing := fakeSessions{err: errors.New("dial tcp 10.0.0.7:6379: connection refused")}

		t.Run("answers 503 DEPENDENCY_UNAVAILABLE in the error envelope", func(t *testing.T) {
			res := post(failing)

			var got struct {
				Error     struct{ Code, Message string }
				RequestID string
			}
			if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil || res.Code != http.StatusServiceUnavailable ||
				got.Error.Code != "DEPENDENCY_UNAVAILABLE" || got.Error.Message == "" || got.RequestID == "" {
				t.Errorf("got %d %s", res.Code, res.Body)
			}
		})

		t.Run("leaks no internal detail", func(t *testing.T) {
			res := post(failing)

			if body := res.Body.String(); strings.Contains(body, "10.0.0.7") || strings.Contains(body, "refused") {
				t.Errorf("body = %s", body)
			}
		})

		t.Run("sets no cookie", func(t *testing.T) {
			res := post(failing)

			if got := res.Header().Values("Set-Cookie"); len(got) != 0 {
				t.Errorf("Set-Cookie = %q", got)
			}
		})
	})
}

func TestAuthorize(t *testing.T) {
	live := fakeSessions{id: "abc123"}

	t.Run("names the session of a valid cookie", func(t *testing.T) {
		res := authorize(live, map[string]string{"Cookie": "session=abc123"})

		if res.Code != 200 || res.Header().Get("X-Session-ID") != "abc123" {
			t.Errorf("got %d %q %s", res.Code, res.Header().Get("X-Session-ID"), res.Body)
		}
	})

	t.Run("ignores a session id sent by the client", func(t *testing.T) {
		res := authorize(live, map[string]string{"Cookie": "session=abc123", "X-Session-ID": "someone-else"})

		if got := res.Header().Get("X-Session-ID"); got != "abc123" {
			t.Errorf("X-Session-ID = %q", got)
		}
	})

	t.Run("answers 401 SESSION_EXPIRED", func(t *testing.T) {
		for name, headers := range map[string]map[string]string{
			"without a cookie":            {},
			"with an empty cookie":        {"Cookie": "session="},
			"with another cookie":         {"Cookie": "theme=dark"},
			"with an expired session":     {"Cookie": "session=gone"},
			"with only the client header": {"X-Session-ID": "abc123"},
		} {
			t.Run(name, func(t *testing.T) {
				res := authorize(live, headers)

				if res.Code != 401 || !strings.Contains(res.Body.String(), `"code":"SESSION_EXPIRED"`) ||
					res.Header().Get("X-Session-ID") != "" {
					t.Errorf("got %d %s", res.Code, res.Body)
				}
			})
		}
	})

	t.Run("answers 503 when the store fails", func(t *testing.T) {
		res := authorize(fakeSessions{err: errors.New("10.0.0.7 refused")}, map[string]string{"Cookie": "session=abc123"})

		if res.Code != 503 || strings.Contains(res.Body.String(), "10.0.0.7") {
			t.Errorf("got %d %s", res.Code, res.Body)
		}
	})
}
