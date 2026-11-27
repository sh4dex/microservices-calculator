package http_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sh4dex/microservices-calculator/libs/httpkit"
	api "github.com/sh4dex/microservices-calculator/services/history/internal/http"
	"github.com/sh4dex/microservices-calculator/services/history/internal/service"
)

func init() { gin.SetMode(gin.TestMode) }

type fakeHistory struct {
	bySession map[string][]service.Entry
	err       error
	cleared   *[]string // sessions asked to be cleared
}

func (f fakeHistory) Clear(_ context.Context, session string) error {
	if f.cleared != nil {
		*f.cleared = append(*f.cleared, session)
	}
	return f.err
}

func (f fakeHistory) List(_ context.Context, session string) ([]service.Entry, error) {
	return f.bySession[session], f.err
}

func get(history api.History, session string) *httptest.ResponseRecorder {
	return call("GET", history, session)
}

func call(method string, history api.History, session string) *httptest.ResponseRecorder {
	router := httpkit.NewRouter(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	api.Register(router, history)
	req := httptest.NewRequest(method, "/api/history", nil)
	if session != "" {
		req.Header.Set("X-Session-ID", session)
	}
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	return res
}

func TestGetHistory(t *testing.T) {
	history := fakeHistory{bySession: map[string][]service.Entry{
		"mine": {{ID: "a", Expression: "1+1", Result: "2", At: time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)}},
	}}

	for name, tc := range map[string]struct {
		history api.History
		session string
		status  int
		body    string
	}{
		"answers the entries of the session": {history, "mine", 200,
			`{"entries":[{"id":"a","expression":"1+1","result":"2","at":"2026-11-27T10:00:00Z"}]}`},
		"answers an empty list to another session": {history, "theirs", 200, `{"entries":[]}`},
		"rejects a request without a session":      {history, "", 401, `"code":"SESSION_EXPIRED"`},
		"answers 503 when the store fails":         {fakeHistory{err: errors.New("10.0.0.7 refused")}, "mine", 503, `"code":"DEPENDENCY_UNAVAILABLE"`},
	} {
		t.Run(name, func(t *testing.T) {
			res := get(tc.history, tc.session)

			if res.Code != tc.status || !strings.Contains(res.Body.String(), tc.body) || strings.Contains(res.Body.String(), "10.0.0.7") {
				t.Errorf("got %d %s", res.Code, res.Body)
			}
		})
	}
}

func TestDeleteHistory(t *testing.T) {
	t.Run("clears only the caller's session and answers 204", func(t *testing.T) {
		cleared := []string{}

		res := call("DELETE", fakeHistory{cleared: &cleared}, "mine")

		if res.Code != 204 || res.Body.Len() != 0 || len(cleared) != 1 || cleared[0] != "mine" {
			t.Errorf("got %d %q, cleared %v", res.Code, res.Body, cleared)
		}
	})

	t.Run("rejects a request without a session", func(t *testing.T) {
		cleared := []string{}

		res := call("DELETE", fakeHistory{cleared: &cleared}, "")

		if res.Code != 401 || len(cleared) != 0 {
			t.Errorf("got %d, cleared %v", res.Code, cleared)
		}
	})

	t.Run("answers 503 when the store fails", func(t *testing.T) {
		res := call("DELETE", fakeHistory{err: errors.New("10.0.0.7 refused")}, "mine")

		if res.Code != 503 || strings.Contains(res.Body.String(), "10.0.0.7") {
			t.Errorf("got %d %s", res.Code, res.Body)
		}
	})
}
