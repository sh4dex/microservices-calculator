// Package store holds the history persistence.
package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sh4dex/microservices-calculator/services/history/internal/service"
)

const (
	maxEntries = 50
	timeout    = 2 * time.Second
)

// add marks the entry as seen and pushes it in one step, so a redelivered event
// can neither be added twice nor be marked and lost. ARGV: entry, TTL ms, limit.
var add = redis.NewScript(`
if redis.call('SET', KEYS[1], 1, 'NX', 'PX', ARGV[2]) then
  redis.call('LPUSH', KEYS[2], ARGV[1])
  redis.call('LTRIM', KEYS[2], 0, ARGV[3] - 1)
  redis.call('PEXPIRE', KEYS[2], ARGV[2])
end
return 0`)

// Redis keeps each session's history in the list history:{session}.
type Redis struct{ client *redis.Client }

// NewRedis returns a store on client.
func NewRedis(client *redis.Client) *Redis { return &Redis{client: client} }

// Add pushes the entry, unless it was added before.
func (r *Redis) Add(ctx context.Context, session string, entry service.Entry, ttl time.Duration) error {
	encoded, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("encode entry: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	keys := []string{"history:seen:" + entry.ID, key(session)}
	return add.Run(ctx, r.client, keys, encoded, ttl.Milliseconds(), maxEntries).Err()
}

// List returns the entries, the last added first, and restarts their TTL.
func (r *Redis) List(ctx context.Context, session string, ttl time.Duration) ([]service.Entry, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var stored *redis.StringSliceCmd
	if _, err := r.client.Pipelined(ctx, func(p redis.Pipeliner) error {
		stored = p.LRange(ctx, key(session), 0, maxEntries-1)
		p.Expire(ctx, key(session), ttl)
		return nil
	}); err != nil {
		return nil, err
	}
	entries := make([]service.Entry, len(stored.Val()))
	for i, encoded := range stored.Val() {
		if err := json.Unmarshal([]byte(encoded), &entries[i]); err != nil {
			return nil, fmt.Errorf("decode entry: %w", err)
		}
	}
	return entries, nil
}

// Clear removes the session's list. The seen markers stay, so a redelivered
// event cannot bring an entry back.
func (r *Redis) Clear(ctx context.Context, session string) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return r.client.Del(ctx, key(session)).Err()
}

func key(session string) string { return "history:" + session }
