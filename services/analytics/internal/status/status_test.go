package status_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/sh4dex/microservices-calculator/services/analytics/internal/status"
)

// ready answers /readyz with the given code.
func ready(t *testing.T, code int) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/readyz" {
			code = 404
		}
		w.WriteHeader(code)
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestParse(t *testing.T) {
	t.Run("reads name=url pairs in order", func(t *testing.T) {
		got, err := status.Parse("b=http://b:1, a=http://a:2")

		want := []status.Target{{Name: "b", URL: "http://b:1"}, {Name: "a", URL: "http://a:2"}}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("got %v, %v", got, err)
		}
	})

	t.Run("rejects", func(t *testing.T) {
		for _, list := range []string{"", "a", "=http://a", "a=", "a=ftp://a", "a=http://a,", "a=://"} {
			if _, err := status.Parse(list); err == nil {
				t.Errorf("%q accepted", list)
			}
		}
	})
}

func TestCheck(t *testing.T) {
	ctx := context.Background()

	t.Run("says up when every service is ready", func(t *testing.T) {
		targets := []status.Target{{Name: "a", URL: ready(t, 200)}, {Name: "b", URL: ready(t, 200)}}

		got := status.NewChecker(targets).Check(ctx)

		want := status.Report{Status: "up", Services: []status.Service{{Name: "a", Status: "up"}, {Name: "b", Status: "up"}}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("says degraded and which services are down, without waiting more than a second", func(t *testing.T) {
		release := make(chan struct{})
		slow := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
		t.Cleanup(slow.Close)
		t.Cleanup(func() { close(release) })
		gone := httptest.NewServer(http.NotFoundHandler())
		gone.Close()
		targets := []status.Target{
			{Name: "ok", URL: ready(t, 200)}, {Name: "unready", URL: ready(t, 503)},
			{Name: "slow", URL: slow.URL}, {Name: "slow2", URL: slow.URL}, {Name: "gone", URL: gone.URL},
		}
		start := time.Now()

		got := status.NewChecker(targets).Check(ctx)

		want := status.Report{Status: "degraded", Services: []status.Service{
			{Name: "ok", Status: "up"}, {Name: "unready", Status: "down"}, {Name: "slow", Status: "down"},
			{Name: "slow2", Status: "down"}, {Name: "gone", Status: "down"},
		}}
		// Asked together: two slow ones cost one timeout.
		if took := time.Since(start); !reflect.DeepEqual(got, want) || took > 1800*time.Millisecond {
			t.Errorf("after %v: %+v", took, got)
		}
	})
}
