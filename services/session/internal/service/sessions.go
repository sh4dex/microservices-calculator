// Package service holds the session use cases.
package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"time"
)

// ttl is how long an unused session lives.
const ttl = 30 * time.Minute

// Store keeps live sessions until their TTL runs out.
type Store interface {
	Save(ctx context.Context, id string, ttl time.Duration) error
	Refresh(ctx context.Context, id string, ttl time.Duration) (bool, error)
}

// The shape of the ids Create makes.
var validID = regexp.MustCompile(`^[0-9a-f]{32}$`)

// Sessions opens anonymous sessions.
type Sessions struct{ store Store }

// New returns the sessions kept in store.
func New(store Store) *Sessions { return &Sessions{store: store} }

// Create stores a new session and returns its 128-bit random id.
func (s *Sessions) Create(ctx context.Context) (string, error) {
	var b [16]byte
	rand.Read(b[:]) // never fails since Go 1.24
	id := hex.EncodeToString(b[:])
	if err := s.store.Save(ctx, id, ttl); err != nil {
		return "", fmt.Errorf("save session: %w", err)
	}
	return id, nil
}

// Refresh extends a live session and reports whether there was one.
func (s *Sessions) Refresh(ctx context.Context, id string) (bool, error) {
	// The id comes from the client: only a well formed one reaches the store.
	if !validID.MatchString(id) {
		return false, nil
	}
	live, err := s.store.Refresh(ctx, id, ttl)
	if err != nil {
		return false, fmt.Errorf("refresh session: %w", err)
	}
	return live, nil
}
