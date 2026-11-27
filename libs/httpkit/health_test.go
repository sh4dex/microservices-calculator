package httpkit_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sh4dex/microservices-calculator/libs/httpkit"
)

var (
	passing httpkit.Check = func(context.Context) error { return nil }
	failing httpkit.Check = func(context.Context) error { return errors.New("dial redis: password=hunter2") }
	hanging httpkit.Check = func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}
)

func getHealth(check httpkit.Check, path string) *response {
	r := newRouter()
	httpkit.RegisterHealth(r, check)
	return do(r, "GET", path, "", nil)
}

func assertOK(t *testing.T, res *response) {
	t.Helper()
	if res.Code != 200 || res.Body.String() != `{"status":"ok"}` {
		t.Errorf("got %d %s", res.Code, res.Body)
	}
}

func TestRegisterHealth(t *testing.T) {
	t.Run("healthz answers ok whatever the dependency does", func(t *testing.T) {
		for name, check := range map[string]httpkit.Check{
			"no dependency":   nil,
			"dependency up":   passing,
			"dependency down": failing,
		} {
			t.Run(name, func(t *testing.T) {
				res := getHealth(check, "/healthz")

				assertOK(t, res)
			})
		}
	})

	t.Run("readyz answers ok", func(t *testing.T) {
		for name, check := range map[string]httpkit.Check{
			"no dependency": nil,
			"dependency up": passing,
		} {
			t.Run(name, func(t *testing.T) {
				res := getHealth(check, "/readyz")

				assertOK(t, res)
			})
		}
	})

	t.Run("readyz answers 503 without leaking why when the dependency is down", func(t *testing.T) {
		res := getHealth(failing, "/readyz")

		assertError(t, res, 503, "DEPENDENCY_UNAVAILABLE", "")
		if strings.Contains(res.Body.String(), "hunter2") {
			t.Errorf("leaked dependency error: %s", res.Body)
		}
	})

	t.Run("readyz gives up on a hanging dependency", func(t *testing.T) {
		start := time.Now()

		res := getHealth(hanging, "/readyz")

		assertError(t, res, 503, "DEPENDENCY_UNAVAILABLE", "")
		if took := time.Since(start); took > 2*time.Second {
			t.Errorf("took %v", took)
		}
	})
}
