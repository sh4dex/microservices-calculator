package http_test

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sh4dex/microservices-calculator/libs/httpkit"
	"github.com/sh4dex/microservices-calculator/libs/httpkit/spectest"
	analytics "github.com/sh4dex/microservices-calculator/services/analytics"
	api "github.com/sh4dex/microservices-calculator/services/analytics/internal/http"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/status"
)

type fixedStatus status.Report

func (f fixedStatus) Check(context.Context) status.Report { return status.Report(f) }

func getDocs(report status.Report, path string) *httptest.ResponseRecorder {
	router := httpkit.NewRouter(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	api.RegisterDocs(router, fixedStatus(report))
	res := httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest("GET", path, nil))
	return res
}

func TestDocs(t *testing.T) {
	t.Run("shows Swagger UI for the four services", func(t *testing.T) {
		res := getDocs(status.Report{}, "/docs")

		if res.Code != 200 || !strings.HasPrefix(res.Header().Get("Content-Type"), "text/html") {
			t.Fatalf("got %d %s", res.Code, res.Header().Get("Content-Type"))
		}
		for _, name := range []string{"calculations", "sessions", "history", "analytics"} {
			if !strings.Contains(res.Body.String(), "/api/"+name+"/openapi.yaml") {
				t.Errorf("no spec of %s", name)
			}
		}
	})

	t.Run("loads only pinned scripts that match their hash", func(t *testing.T) {
		page := getDocs(status.Report{}, "/docs").Body.String()

		if strings.Count(page, "https://") != strings.Count(page, `integrity="sha384-`) || strings.Count(page, "swagger-ui-dist@5.34.1/") != 3 {
			t.Errorf("page = %s", page)
		}
	})

	t.Run("answers the status with 200 even when degraded", func(t *testing.T) {
		report := status.Report{Status: "degraded", Services: []status.Service{{Name: "history", Status: "down"}}}

		res := getDocs(report, "/api/status")

		want := `{"status":"degraded","services":[{"name":"history","status":"down"}]}`
		if res.Code != 200 || res.Body.String() != want {
			t.Errorf("got %d %s", res.Code, res.Body)
		}
		if err := spectest.Check(analytics.OpenAPI, "GET", "/api/status", res); err != nil {
			t.Error(err)
		}
	})
}
