package service_test

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/sh4dex/microservices-calculator/services/session/internal/service"
)

type fakeStore struct {
	saved map[string]time.Duration
	err   error
}

func (f *fakeStore) Save(_ context.Context, id string, ttl time.Duration) error {
	if f.err != nil {
		return f.err
	}
	f.saved[id] = ttl
	return nil
}

func TestSessions(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		newStore := func() *fakeStore { return &fakeStore{saved: map[string]time.Duration{}} }

		t.Run("stores the id it returns for 30 minutes", func(t *testing.T) {
			store := newStore()

			id, err := service.New(store).Create(context.Background())

			if err != nil || len(store.saved) != 1 || store.saved[id] != 30*time.Minute {
				t.Errorf("id = %q, err = %v, saved = %v", id, err, store.saved)
			}
		})

		t.Run("gives each session its own 128-bit hex id", func(t *testing.T) {
			sessions := service.New(newStore())
			hex128 := regexp.MustCompile(`^[0-9a-f]{32}$`)

			first, _ := sessions.Create(context.Background())
			second, _ := sessions.Create(context.Background())

			if !hex128.MatchString(first) || !hex128.MatchString(second) || first == second {
				t.Errorf("ids = %q, %q", first, second)
			}
		})

		t.Run("returns no id when the store fails", func(t *testing.T) {
			down := errors.New("down")

			id, err := service.New(&fakeStore{err: down}).Create(context.Background())

			if id != "" || !errors.Is(err, down) {
				t.Errorf("id = %q, err = %v", id, err)
			}
		})
	})
}
