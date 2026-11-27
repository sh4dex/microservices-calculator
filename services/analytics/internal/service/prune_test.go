package service_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/sh4dex/microservices-calculator/services/analytics/internal/service"
)

type pruner struct {
	fakeStore
	mu   sync.Mutex
	ages []time.Duration
	err  error
}

func (p *pruner) Prune(_ context.Context, olderThan time.Duration) (int64, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.ages = append(p.ages, olderThan)
	return 0, p.err
}

func (p *pruner) calls() []time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]time.Duration(nil), p.ages...)
}

func TestKeepPruning(t *testing.T) {
	for name, err := range map[string]error{"prunes at start and then regularly": nil, "carries on after a failure": errors.New("down")} {
		t.Run(name, func(t *testing.T) {
			store := &pruner{err: err}
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan struct{})

			go func() {
				defer close(done)
				service.New(store).KeepPruning(ctx, 20*time.Millisecond, slog.New(slog.NewJSONHandler(io.Discard, nil)))
			}()
			for deadline := time.Now().Add(2 * time.Second); len(store.calls()) < 3 && time.Now().Before(deadline); {
				time.Sleep(5 * time.Millisecond)
			}
			cancel()

			<-done
			if calls := store.calls(); len(calls) < 3 || calls[0] != 7*24*time.Hour {
				t.Errorf("calls = %v", calls)
			}
		})
	}
}
