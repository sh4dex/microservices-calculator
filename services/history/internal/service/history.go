// Package service holds the history use cases.
package service

import (
	"context"
	"fmt"
	"slices"
	"time"
)

// ttl matches the session: history lives only as long as the calculator is in use.
const ttl = 30 * time.Minute

// Entry is one past calculation.
type Entry struct {
	ID         string    `json:"id"`
	Expression string    `json:"expression"`
	Result     string    `json:"result"`
	At         time.Time `json:"at"`
}

// Store keeps the latest entries of each session until their TTL runs out.
type Store interface {
	// Add stores an entry once, however often it is offered.
	Add(ctx context.Context, session string, entry Entry, ttl time.Duration) error
	// List returns the entries of a session and restarts their TTL.
	List(ctx context.Context, session string, ttl time.Duration) ([]Entry, error)
	Clear(ctx context.Context, session string) error
}

// History records and lists the calculations of a session.
type History struct{ store Store }

// New returns the history kept in store.
func New(store Store) *History { return &History{store: store} }

// Record adds a calculation to the session's history.
func (h *History) Record(ctx context.Context, session string, entry Entry) error {
	if err := h.store.Add(ctx, session, entry, ttl); err != nil {
		return fmt.Errorf("add to history: %w", err)
	}
	return nil
}

// List returns the session's calculations, newest first.
func (h *History) List(ctx context.Context, session string) ([]Entry, error) {
	entries, err := h.store.List(ctx, session, ttl)
	if err != nil {
		return nil, fmt.Errorf("list history: %w", err)
	}
	// Replicas consume in parallel, so the stored order can differ from the real one.
	slices.SortStableFunc(entries, func(a, b Entry) int { return b.At.Compare(a.At) })
	return entries, nil
}

// Clear removes the session's calculations.
func (h *History) Clear(ctx context.Context, session string) error {
	if err := h.store.Clear(ctx, session); err != nil {
		return fmt.Errorf("clear history: %w", err)
	}
	return nil
}
