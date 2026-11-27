// Package service holds the session use cases.
package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// ttl is how long an unused session lives.
const ttl = 30 * time.Minute

// Store keeps live sessions until their TTL runs out.
type Store interface {
	Save(ctx context.Context, id string, ttl time.Duration) error
}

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
