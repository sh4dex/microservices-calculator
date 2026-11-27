package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sh4dex/microservices-calculator/services/analytics/internal/service"
)

type fakeStore struct {
	recorded []service.Calculation
	err      error
}

func (f *fakeStore) Record(_ context.Context, c service.Calculation) error {
	f.recorded = append(f.recorded, c)
	return f.err
}

func TestAnalyticsRecord(t *testing.T) {
	ctx := context.Background()
	const id = "3f2c9a1e-7b4d-4c8a-9e21-5d6f7a8b9c0d"

	t.Run("records every operator name there is", func(t *testing.T) {
		store := &fakeStore{}
		operators := map[string]int{
			"plus": 1, "minus": 2, "multiplication": 3, "division": 4, "power": 5, "sqrt": 6, "percentage": 7, "negation": 8,
		}

		err := service.New(store).Record(ctx, service.Calculation{ID: id, Operators: operators})

		if err != nil || len(store.recorded) != 1 {
			t.Errorf("err = %v, recorded = %v", err, store.recorded)
		}
	})

	t.Run("rejects as invalid, without storing", func(t *testing.T) {
		for name, calculation := range map[string]service.Calculation{
			"a missing id":     {},
			"an id not a UUID": {ID: "1"},
			"an unknown name":  {ID: id, Operators: map[string]int{"modulo": 1}},
			"a zero count":     {ID: id, Operators: map[string]int{"plus": 0}},
			"a negative count": {ID: id, Operators: map[string]int{"plus": -1}},
			"an absurd count":  {ID: id, Operators: map[string]int{"plus": 257}},
		} {
			t.Run(name, func(t *testing.T) {
				store := &fakeStore{}

				err := service.New(store).Record(ctx, calculation)

				if !errors.Is(err, service.ErrInvalid) || len(store.recorded) != 0 {
					t.Errorf("err = %v, recorded = %v", err, store.recorded)
				}
			})
		}
	})

	t.Run("reports a failing store as not invalid", func(t *testing.T) {
		down := errors.New("down")

		err := service.New(&fakeStore{err: down}).Record(ctx, service.Calculation{ID: id})

		if !errors.Is(err, down) || errors.Is(err, service.ErrInvalid) {
			t.Errorf("err = %v", err)
		}
	})
}
