// Package service holds the analytics use cases.
package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"
)

// maxCount is more than the longest expression the calculator accepts can hold.
const maxCount = 1100

// ErrInvalid marks a calculation that can never be recorded, however often it is tried.
var ErrInvalid = errors.New("invalid calculation")

var (
	validID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	// operators are the stable names the calculation service publishes.
	operators = map[string]bool{
		"plus": true, "minus": true, "multiplication": true, "division": true,
		"power": true, "sqrt": true, "percentage": true, "negation": true,
	}
)

// Calculation is what analytics keeps of one: no expression, result or session.
type Calculation struct {
	ID string
	// Operators maps each operator name to the times it appears.
	Operators map[string]int
}

// Store counts calculations.
type Store interface {
	// Record counts a calculation exactly once, however often it is offered.
	Record(ctx context.Context, calculation Calculation) error
	// Totals returns the number of calculations and the count of every operator
	// used so far, as of one moment.
	Totals(ctx context.Context) (calculations int64, operators map[string]int64, err error)
	// Prune forgets which calculations were counted longer ago than olderThan,
	// without changing any count.
	Prune(ctx context.Context, olderThan time.Duration) (removed int64, err error)
}

// Analytics counts calculator usage.
type Analytics struct{ store Store }

// New returns the analytics kept in store.
func New(store Store) *Analytics { return &Analytics{store: store} }

// Record counts one calculation and its operators.
func (a *Analytics) Record(ctx context.Context, calculation Calculation) error {
	if !validID.MatchString(calculation.ID) {
		return fmt.Errorf("%w: id %q", ErrInvalid, calculation.ID)
	}
	for name, count := range calculation.Operators {
		if !operators[name] || count < 1 || count > maxCount {
			return fmt.Errorf("%w: operator %q counted %d", ErrInvalid, name, count)
		}
	}
	if err := a.store.Record(ctx, calculation); err != nil {
		return fmt.Errorf("record calculation: %w", err)
	}
	return nil
}
