// Package service holds the calculation use case.
package service

import (
	"crypto/rand"
	"fmt"

	"github.com/sh4dex/microservices-calculator/services/calculation/internal/domain"
)

// Calculation is one successful evaluation.
type Calculation struct {
	ID         string `json:"id"`
	Expression string `json:"expression"`
	Result     string `json:"result"`
}

// Calculate evaluates the expression and gives the calculation its identity.
func Calculate(expression string) (Calculation, error) {
	result, err := domain.Evaluate(expression)
	if err != nil {
		return Calculation{}, fmt.Errorf("evaluate: %w", err)
	}
	return Calculation{ID: newID(), Expression: expression, Result: result}, nil
}

// newID returns a random (version 4) UUID.
func newID() string {
	var b [16]byte
	rand.Read(b[:]) // never fails since Go 1.24
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}
