package domain_test

import (
	"errors"
	"testing"
	"unicode/utf8"

	"github.com/sh4dex/microservices-calculator/services/calculation/internal/domain"
)

// FuzzEvaluate: whatever the input, the answer is a result or a domain error, never a panic.
func FuzzEvaluate(f *testing.F) {
	for _, seed := range []string{
		"", "(5-8)*10", "1/(2-2)", "5**3", "cheese", ".", "5.", "1.2.3", "((((", "))))",
		"--+-5", " 1 ", "1\x002", "5×3", "9999999999999999*9999999999999999", "0.0000000001/3",
		"9^9^9", "√-4", "50+10%", "0^-1", "(-8)^0.5", "√√√2", "2^-0.5%",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, expression string) {
		// The handler refuses anything longer.
		if utf8.RuneCountInString(expression) > 1100 {
			t.Skip()
		}

		result, _, err := domain.Evaluate(expression)

		var domainErr *domain.Error
		switch {
		case err != nil && !errors.As(err, &domainErr):
			t.Errorf("not a domain error: %v", err)
		case err == nil && result == "":
			t.Errorf("no result and no error for %q", expression)
		}
	})
}
