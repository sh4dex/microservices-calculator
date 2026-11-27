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
	api "github.com/sh4dex/microservices-calculator/services/analytics/internal/http"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/service"
)

func init() { gin.SetMode(gin.TestMode) }

type fakeStore struct{ err error }

func (f fakeStore) Record(context.Context, service.Calculation) error { return f.err }

func (f fakeStore) Prune(context.Context, time.Duration) (int64, error) { return 0, f.err }

func (f fakeStore) Totals(context.Context) (int64, map[string]int64, error) {
	return 2, map[string]int64{"minus": 3}, f.err
}

func get(store service.Store, path string) *httptest.ResponseRecorder {
	router := httpkit.NewRouter(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	api.Register(router, service.New(store))
	res := httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest("GET", path, nil))
	return res
}

func TestQueries(t *testing.T) {
	down := fakeStore{err: errors.New("10.0.0.7 refused")}

	for name, tc := range map[string]struct {
		store  fakeStore
		path   string
		status int
		body   string
	}{
		"summary answers the totals": {fakeStore{}, "/api/analytics/summary", 200,
			`{"totalCalculations":2,"operations":[{"name":"minus","count":3},{"name":"division","count":0},`},
		"operation answers its count":      {fakeStore{}, "/api/analytics/operations/minus", 200, `{"name":"minus","count":3}`},
		"unknown operation is not found":   {fakeStore{}, "/api/analytics/operations/modulo", 404, `"code":"NOT_FOUND"`},
		"summary answers 503 on failure":   {down, "/api/analytics/summary", 503, `"code":"DEPENDENCY_UNAVAILABLE"`},
		"operation answers 503 on failure": {down, "/api/analytics/operations/minus", 503, `"code":"DEPENDENCY_UNAVAILABLE"`},
	} {
		t.Run(name, func(t *testing.T) {
			res := get(tc.store, tc.path)

			if res.Code != tc.status || !strings.Contains(res.Body.String(), tc.body) || strings.Contains(res.Body.String(), "10.0.0.7") {
				t.Errorf("got %d %s", res.Code, res.Body)
			}
		})
	}
}
