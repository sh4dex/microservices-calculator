// Package service holds the calculation use case.
package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"time"

	"github.com/sh4dex/microservices-calculator/services/calculation/internal/domain"
)

// publishTimeout is the longest a user waits for an event store that is not answering.
const publishTimeout = 500 * time.Millisecond

// Calculation is one successful evaluation.
type Calculation struct {
	ID         string `json:"id"`
	Expression string `json:"expression"`
	Result     string `json:"result"`
}

// Event announces a completed calculation to history and analytics.
type Event struct {
	ID         string
	SessionID  string
	Expression string
	Result     string
	// Operators maps each operator name to the times it appears.
	Operators map[string]int
	At        time.Time
}

// Publisher delivers events.
type Publisher interface {
	Publish(ctx context.Context, event Event) error
}

// Calculator evaluates expressions and announces the results.
type Calculator struct {
	publisher Publisher
	logger    *slog.Logger
}

// New returns a calculator publishing to publisher.
func New(publisher Publisher, logger *slog.Logger) *Calculator {
	return &Calculator{publisher: publisher, logger: logger}
}

// Calculate evaluates the expression and gives the calculation its identity.
func (c *Calculator) Calculate(ctx context.Context, sessionID, expression string) (Calculation, error) {
	result, operators, err := domain.Evaluate(expression)
	if err != nil {
		return Calculation{}, fmt.Errorf("evaluate: %w", err)
	}
	calculation := Calculation{ID: newID(), Expression: expression, Result: result}

	// A caller that leaves now has still made the calculation.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), publishTimeout)
	defer cancel()
	event := Event{
		ID: calculation.ID, SessionID: sessionID, Expression: expression, Result: result,
		Operators: operators, At: time.Now().UTC(),
	}
	// shortcut: an event that cannot be published is lost to history and analytics;
	// an outbox is needed if that stops being acceptable.
	if err := c.publisher.Publish(ctx, event); err != nil {
		c.logger.Error("event not published", "calculationId", calculation.ID, "error", err.Error())
	}
	return calculation, nil
}

// newID returns a random (version 4) UUID.
func newID() string {
	var b [16]byte
	rand.Read(b[:]) // never fails since Go 1.24
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}
