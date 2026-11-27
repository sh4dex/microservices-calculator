// Package store holds the session persistence.
package store

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// timeout leaves room to answer 503 before the web app gives up (5 s).
const timeout = 2 * time.Second

// Redis keeps each session under the key session:{id}.
type Redis struct{ client *redis.Client }

// NewRedis returns a store on client. The client needs ContextTimeoutEnabled
// for the timeout to cover a server that accepts and never replies.
func NewRedis(client *redis.Client) *Redis { return &Redis{client: client} }

// Save creates the session, to be removed by Redis after ttl.
func (r *Redis) Save(ctx context.Context, id string, ttl time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return r.client.Set(ctx, "session:"+id, 1, ttl).Err()
}
