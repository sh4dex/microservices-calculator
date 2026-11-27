package httpkit_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sh4dex/microservices-calculator/libs/httpkit"
)

func TestHealth(t *testing.T) {
	failing := func(context.Context) error { return errors.New("dial redis: password=hunter2") }
	passing := func(context.Context) error { return nil }

	for name, tc := range map[string]struct {
		check httpkit.Check
		ready int
	}{
		"no dependency":   {nil, 200},
		"dependency up":   {passing, 200},
		"dependency down": {failing, 503},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRouter()
			httpkit.RegisterHealth(r, tc.check)

			live := do(r, "GET", "/healthz", "", nil)
			if live.Code != 200 || live.Body.String() != `{"status":"ok"}` {
				t.Errorf("healthz = %d %s", live.Code, live.Body)
			}
			ready := do(r, "GET", "/readyz", "", nil)
			if tc.ready == 200 {
				if ready.Code != 200 || ready.Body.String() != `{"status":"ok"}` {
					t.Errorf("readyz = %d %s", ready.Code, ready.Body)
				}
				return
			}
			assertError(t, ready, 503, "DEPENDENCY_UNAVAILABLE", "")
			if strings.Contains(ready.Body.String(), "hunter2") {
				t.Errorf("leaked dependency error: %s", ready.Body)
			}
		})
	}
}

func TestReadyzGivesUpOnAHangingDependency(t *testing.T) {
	r := newRouter()
	httpkit.RegisterHealth(r, func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	})
	start := time.Now()
	assertError(t, do(r, "GET", "/readyz", "", nil), 503, "DEPENDENCY_UNAVAILABLE", "")
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("took %v", took)
	}
}
