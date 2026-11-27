// Package consumer feeds analytics from the calculation event stream.
package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sh4dex/microservices-calculator/services/analytics/internal/service"
)

const (
	stream = "calculations.completed"
	group  = "analytics"
	batch  = 10
	// recordTimeout stops one unanswered write from stalling the stream.
	recordTimeout = 5 * time.Second
)

// Recorder counts a calculation exactly once. It reports service.ErrInvalid for
// one that can never be counted.
type Recorder interface {
	Record(ctx context.Context, calculation service.Calculation) error
}

// Consumer reads the stream as one member of the "analytics" group. An event is
// acknowledged only once counted; until then it is delivered again.
type Consumer struct {
	// Block is how long a read waits for new events, which also bounds shutdown.
	Block time.Duration
	// RetryAfter is how long an unacknowledged event waits before another try.
	RetryAfter time.Duration

	events   *redis.Client
	recorder Recorder
	logger   *slog.Logger
	name     string
}

// New returns a consumer of the stream in events.
func New(events *redis.Client, recorder Recorder, logger *slog.Logger) *Consumer {
	// The container's hostname is unique among the replicas.
	name, err := os.Hostname()
	if err != nil {
		name = group
	}
	return &Consumer{
		Block: 2 * time.Second, RetryAfter: 5 * time.Second,
		events: events, recorder: recorder, logger: logger, name: name,
	}
}

// Run consumes until ctx is cancelled, riding out outages of either store.
func (c *Consumer) Run(ctx context.Context) {
	grouped := false
	for ctx.Err() == nil {
		var err error
		if !grouped {
			err = c.createGroup(ctx)
			grouped = err == nil
		}
		if err == nil {
			err = c.step(ctx)
		}
		if err == nil || ctx.Err() != nil {
			continue
		}
		// The stream or group vanished, for example after the event store lost its data.
		if strings.HasPrefix(err.Error(), "NOGROUP") {
			grouped = false
			continue
		}
		c.logger.Error("consume events", "error", err.Error())
		select {
		case <-ctx.Done():
		case <-time.After(c.RetryAfter):
		}
	}
}

// createGroup starts the group at the first event, so none published earlier is skipped.
func (c *Consumer) createGroup(ctx context.Context) error {
	err := c.events.XGroupCreateMkStream(ctx, stream, group, "0").Err()
	if err != nil && strings.HasPrefix(err.Error(), "BUSYGROUP") {
		return nil
	}
	return err
}

// step retries what has waited too long, then reads what is new.
func (c *Consumer) step(ctx context.Context) error {
	stale, _, err := c.events.XAutoClaim(ctx, &redis.XAutoClaimArgs{
		Stream: stream, Group: group, Consumer: c.name, MinIdle: c.RetryAfter, Start: "0", Count: batch,
	}).Result()
	if err != nil {
		return err
	}
	for _, message := range stale {
		c.handle(ctx, message)
	}

	read, err := c.events.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group: group, Consumer: c.name, Streams: []string{stream, ">"}, Count: batch, Block: c.Block,
	}).Result()
	if errors.Is(err, redis.Nil) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, s := range read {
		for _, message := range s.Messages {
			c.handle(ctx, message)
		}
	}
	return nil
}

func (c *Consumer) handle(ctx context.Context, message redis.XMessage) {
	if ctx.Err() != nil {
		return // shutting down: what is not acknowledged is delivered again
	}
	calculation, err := decode(message.Values)
	if err == nil {
		recording, cancel := context.WithTimeout(ctx, recordTimeout)
		defer cancel()
		err = c.recorder.Record(recording, calculation)
	}
	switch {
	case errors.Is(err, service.ErrInvalid):
		// It can never succeed, so it is acknowledged rather than retried forever.
		c.logger.Error("malformed event dropped", "eventId", message.ID, "error", err.Error())
	case err != nil:
		c.logger.Error("event not counted", "eventId", message.ID, "error", err.Error())
		return
	}
	if err := c.events.XAck(ctx, stream, group, message.ID).Err(); err != nil {
		// It will be delivered again and found already counted.
		c.logger.Error("event not acknowledged", "eventId", message.ID, "error", err.Error())
	}
}

// decode takes only what analytics keeps; the expression and session are left behind.
func decode(values map[string]any) (service.Calculation, error) {
	id, _ := values["id"].(string)
	encoded, _ := values["operators"].(string)
	var operators map[string]int
	// "null" decodes without error and leaves the map nil.
	if err := json.Unmarshal([]byte(encoded), &operators); err != nil || operators == nil {
		return service.Calculation{}, service.ErrInvalid
	}
	return service.Calculation{ID: id, Operators: operators}, nil
}
