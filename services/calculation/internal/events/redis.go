// Package events publishes calculation events.
package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sh4dex/microservices-calculator/services/calculation/internal/service"
)

const (
	stream = "calculations.completed"
	// maxLength bounds the stream; consumers further behind than this lose events.
	maxLength = 200_000
)

// Redis appends events to a Redis stream.
type Redis struct{ client *redis.Client }

// NewRedis returns a publisher on client. The client needs ContextTimeoutEnabled
// for a deadline to cover a server that accepts and never replies.
func NewRedis(client *redis.Client) *Redis { return &Redis{client: client} }

// Publish appends one event.
func (r *Redis) Publish(ctx context.Context, event service.Event) error {
	operators, err := json.Marshal(event.Operators)
	if err != nil {
		return fmt.Errorf("encode operators: %w", err)
	}
	return r.client.XAdd(ctx, &redis.XAddArgs{
		Stream: stream,
		MaxLen: maxLength,
		Approx: true,
		Values: map[string]any{
			"id":         event.ID,
			"sessionId":  event.SessionID,
			"expression": event.Expression,
			"result":     event.Result,
			"operators":  operators,
			"at":         event.At.Format(time.RFC3339Nano),
		},
	}).Err()
}
