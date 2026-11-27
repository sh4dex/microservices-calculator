package service_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"maps"
	"testing"
	"time"

	"github.com/sh4dex/microservices-calculator/services/calculation/internal/service"
)

// publisher records what it is given. With hang set it waits for the deadline.
type publisher struct {
	events []service.Event
	err    error
	hang   bool
	ctxErr error // the context state seen on arrival
}

func (p *publisher) Publish(ctx context.Context, event service.Event) error {
	p.ctxErr = ctx.Err()
	if p.hang {
		<-ctx.Done()
		return ctx.Err()
	}
	p.events = append(p.events, event)
	return p.err
}

func calculate(ctx context.Context, p *publisher, expression string) (service.Calculation, string, error) {
	logs := &bytes.Buffer{}
	calculator := service.New(p, slog.New(slog.NewJSONHandler(logs, nil)))
	got, err := calculator.Calculate(ctx, "session-1", expression)
	return got, logs.String(), err
}

func TestCalculate(t *testing.T) {
	ctx := context.Background()

	t.Run("publishes the completed calculation", func(t *testing.T) {
		p := &publisher{}
		before := time.Now()

		got, _, err := calculate(ctx, p, "(5-8)*10")

		if err != nil || len(p.events) != 1 {
			t.Fatalf("err = %v, events = %v", err, p.events)
		}
		event := p.events[0]
		if event.ID != got.ID || event.SessionID != "session-1" || event.Expression != "(5-8)*10" || event.Result != "-30" ||
			!maps.Equal(event.Operators, map[string]int{"minus": 1, "multiplication": 1}) ||
			event.At.Before(before) || event.At.After(time.Now()) {
			t.Errorf("event = %+v", event)
		}
	})

	t.Run("publishes nothing for a failed calculation", func(t *testing.T) {
		for _, expression := range []string{"5/0", "5+", "cheese"} {
			p := &publisher{}

			_, _, err := calculate(ctx, p, expression)

			if err == nil || len(p.events) != 0 {
				t.Errorf("%q: err = %v, events = %v", expression, err, p.events)
			}
		}
	})

	t.Run("returns the result and logs when publishing fails", func(t *testing.T) {
		got, logs, err := calculate(ctx, &publisher{err: errors.New("stream down")}, "1+1")

		if err != nil || got.Result != "2" || !bytes.Contains([]byte(logs), []byte("stream down")) {
			t.Errorf("got %+v, %v, logs %s", got, err, logs)
		}
	})

	t.Run("gives up on a hanging publisher within a second", func(t *testing.T) {
		start := time.Now()

		got, logs, err := calculate(ctx, &publisher{hang: true}, "1+1")

		if took := time.Since(start); err != nil || got.Result != "2" || took > time.Second || logs == "" {
			t.Errorf("got %+v, %v after %v, logs %q", got, err, took, logs)
		}
	})

	t.Run("publishes even if the caller has gone", func(t *testing.T) {
		gone, cancel := context.WithCancel(ctx)
		cancel()
		p := &publisher{}

		_, _, err := calculate(gone, p, "1+1")

		if err != nil || len(p.events) != 1 || p.ctxErr != nil {
			t.Errorf("err = %v, events = %v, context = %v", err, p.events, p.ctxErr)
		}
	})
}
