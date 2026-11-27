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
	id  string
	err error
}

func (f fakeSessions) Create(context.Context) (string, error) { return f.id, f.err }

func post(sessions api.Creator) *httptest.ResponseRecorder {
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
