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

func (f *fakeStore) Refresh(_ context.Context, id string, ttl time.Duration) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	if _, live := f.saved[id]; !live {
		return false, nil
	}
	f.saved[id] = ttl
	return true, nil
}

func TestSessions(t *testing.T) {
	t.Run("Refresh", func(t *testing.T) {
		const id = "0123456789abcdef0123456789abcdef"

		t.Run("gives a live session another 30 minutes", func(t *testing.T) {
			store := &fakeStore{saved: map[string]time.Duration{id: time.Second}}

			live, err := service.New(store).Refresh(context.Background(), id)

			if !live || err != nil || store.saved[id] != 30*time.Minute {
				t.Errorf("live = %v, err = %v, saved = %v", live, err, store.saved)
			}
		})

		t.Run("does not revive an unknown session", func(t *testing.T) {
			store := &fakeStore{saved: map[string]time.Duration{}}

			live, err := service.New(store).Refresh(context.Background(), id)

			if live || err != nil || len(store.saved) != 0 {
				t.Errorf("live = %v, err = %v, saved = %v", live, err, store.saved)
			}
		})

		t.Run("refuses a malformed id without asking the store", func(t *testing.T) {
			for _, malformed := range []string{"", "abc", id + "0", "0123456789ABCDEF0123456789ABCDEF", "../" + id[3:]} {
				// A store that fails shows whether it was called.
				live, err := service.New(&fakeStore{err: errors.New("called")}).Refresh(context.Background(), malformed)

				if live || err != nil {
					t.Errorf("%q: live = %v, err = %v", malformed, live, err)
				}
			}
		})

		t.Run("reports a failing store", func(t *testing.T) {
			down := errors.New("down")

			live, err := service.New(&fakeStore{err: down}).Refresh(context.Background(), id)

			if live || !errors.Is(err, down) {
				t.Errorf("live = %v, err = %v", live, err)
			}
		})
	})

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
