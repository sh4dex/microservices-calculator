package service

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
)

// ErrUnknownOperator means there is no operator of that name.
var ErrUnknownOperator = errors.New("unknown operator")

// Operation is how often one operator has been used.
type Operation struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// Summary is the usage of the whole calculator.
type Summary struct {
	TotalCalculations int64 `json:"totalCalculations"`
	// Operations lists every operator, the most used first.
	Operations []Operation `json:"operations"`
}

// Summary returns the totals, including operators never used.
func (a *Analytics) Summary(ctx context.Context) (Summary, error) {
	calculations, counts, err := a.store.Totals(ctx)
	if err != nil {
		return Summary{}, fmt.Errorf("read totals: %w", err)
	}
	all := make([]Operation, 0, len(operators))
	for name := range operators {
		all = append(all, Operation{Name: name, Count: counts[name]})
	}
	slices.SortFunc(all, func(a, b Operation) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Name, b.Name))
	})
	return Summary{TotalCalculations: calculations, Operations: all}, nil
}

// Operation returns the usage of one operator.
func (a *Analytics) Operation(ctx context.Context, name string) (Operation, error) {
	if !operators[name] {
		return Operation{}, ErrUnknownOperator
	}
	_, counts, err := a.store.Totals(ctx)
	if err != nil {
		return Operation{}, fmt.Errorf("read totals: %w", err)
	}
	return Operation{Name: name, Count: counts[name]}, nil
}
