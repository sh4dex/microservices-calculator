package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sh4dex/microservices-calculator/services/history/internal/service"
)

type fakeStore struct {
	session string
	added   []service.Entry
	entries []service.Entry
	ttl     time.Duration
	err     error
}

func (f *fakeStore) Add(_ context.Context, session string, entry service.Entry, ttl time.Duration) error {
	f.session, f.ttl = session, ttl
	f.added = append(f.added, entry)
	return f.err
}

func (f *fakeStore) List(_ context.Context, session string, ttl time.Duration) ([]service.Entry, error) {
	f.session, f.ttl = session, ttl
	return f.entries, f.err
}

func (f *fakeStore) Clear(_ context.Context, session string) error {
	f.session, f.entries = session, nil
	return f.err
}

func TestHistory(t *testing.T) {
	ctx := context.Background()
	at := func(minute int) time.Time { return time.Date(2026, 11, 27, 10, minute, 0, 0, time.UTC) }

	t.Run("keeps an entry for the session's 30 minutes", func(t *testing.T) {
		store := &fakeStore{}

		err := service.New(store).Record(ctx, "s1", service.Entry{ID: "a"})

		if err != nil || store.session != "s1" || store.ttl != 30*time.Minute || len(store.added) != 1 {
			t.Errorf("err = %v, store = %+v", err, store)
		}
	})

	t.Run("lists newest first even if stored out of order", func(t *testing.T) {
		store := &fakeStore{entries: []service.Entry{{ID: "old", At: at(1)}, {ID: "new", At: at(3)}, {ID: "mid", At: at(2)}}}

		got, err := service.New(store).List(ctx, "s1")

		if err != nil || len(got) != 3 || got[0].ID != "new" || got[1].ID != "mid" || got[2].ID != "old" {
			t.Errorf("got %+v, %v", got, err)
		}
	})

	t.Run("clears the history of the session", func(t *testing.T) {
		store := &fakeStore{entries: []service.Entry{{ID: "a"}}}

		err := service.New(store).Clear(ctx, "s1")

		if err != nil || store.session != "s1" || len(store.entries) != 0 {
			t.Errorf("err = %v, store = %+v", err, store)
		}
	})

	t.Run("reports a failing store", func(t *testing.T) {
		down := errors.New("down")
		history := service.New(&fakeStore{err: down})

		_, listErr := history.List(ctx, "s1")
		recordErr := history.Record(ctx, "s1", service.Entry{})
		clearErr := history.Clear(ctx, "s1")

		if !errors.Is(listErr, down) || !errors.Is(recordErr, down) || !errors.Is(clearErr, down) {
			t.Errorf("errors = %v, %v, %v", listErr, recordErr, clearErr)
		}
	})
}
