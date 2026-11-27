package service_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/sh4dex/microservices-calculator/services/analytics/internal/service"
)

type fakeStore struct {
	recorded     []service.Calculation
	calculations int64
	operators    map[string]int64
	err          error
}

func (f *fakeStore) Prune(context.Context, time.Duration) (int64, error) { return 0, f.err }

func (f *fakeStore) Totals(context.Context) (int64, map[string]int64, error) {
	return f.calculations, f.operators, f.err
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

	t.Run("records as many operators as the longest expression holds", func(t *testing.T) {
		store := &fakeStore{}

		err := service.New(store).Record(ctx, service.Calculation{ID: id, Operators: map[string]int{"negation": 1100}})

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
			"an absurd count":  {ID: id, Operators: map[string]int{"plus": 1101}},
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

func TestAnalyticsSummary(t *testing.T) {
	ctx := context.Background()
	store := &fakeStore{calculations: 4, operators: map[string]int64{"minus": 3, "sqrt": 5, "plus": 3}}
	all := []service.Operation{
		{Name: "sqrt", Count: 5}, {Name: "minus", Count: 3}, {Name: "plus", Count: 3},
		{Name: "division", Count: 0}, {Name: "multiplication", Count: 0}, {Name: "negation", Count: 0}, {Name: "percentage", Count: 0}, {Name: "power", Count: 0},
	}

	t.Run("lists all eight operators, most used first and ties by name", func(t *testing.T) {
		got, err := service.New(store).Summary(ctx)

		if err != nil || got.TotalCalculations != 4 || !slices.Equal(got.Operations, all) {
			t.Errorf("got %+v, %v", got, err)
		}
	})

	t.Run("lists all eight at zero before any calculation", func(t *testing.T) {
		got, err := service.New(&fakeStore{}).Summary(ctx)

		if err != nil || got.TotalCalculations != 0 || len(got.Operations) != 8 || got.Operations[0] != (service.Operation{Name: "division", Count: 0}) {
			t.Errorf("got %+v, %v", got, err)
		}
	})

	t.Run("answers one operator, used or not", func(t *testing.T) {
		for name, want := range map[string]int64{"minus": 3, "power": 0} {
			got, err := service.New(store).Operation(ctx, name)

			if err != nil || got != (service.Operation{Name: name, Count: want}) {
				t.Errorf("%s: got %+v, %v", name, got, err)
			}
		}
	})

	t.Run("does not know any other operator", func(t *testing.T) {
		for _, name := range []string{"", "modulo", "Minus", "-"} {
			_, err := service.New(store).Operation(ctx, name)

			if !errors.Is(err, service.ErrUnknownOperator) {
				t.Errorf("%q: err = %v", name, err)
			}
		}
	})

	t.Run("reports a failing store", func(t *testing.T) {
		down := errors.New("down")
		analytics := service.New(&fakeStore{err: down})

		_, summaryErr := analytics.Summary(ctx)
		_, operationErr := analytics.Operation(ctx, "plus")

		if !errors.Is(summaryErr, down) || !errors.Is(operationErr, down) {
			t.Errorf("errors = %v, %v", summaryErr, operationErr)
		}
	})
}
