package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/sh4dex/microservices-calculator/services/calculation/internal/domain"
)

func TestEvaluate(t *testing.T) {
	results := func(cases map[string]string) func(*testing.T) {
		return func(t *testing.T) {
			for expression, want := range cases {
				t.Run(expression, func(t *testing.T) {
					got, err := domain.Evaluate(expression)

					if err != nil || got != want {
						t.Errorf("got %q, %v; want %q", got, err, want)
					}
				})
			}
		}
	}

	t.Run("applies precedence", results(map[string]string{"2+3*4": "14", "2*3+4": "10", "10-6/2": "7"}))
	t.Run("associates to the left", results(map[string]string{"10-4-3": "3", "100/10/5": "2", "8/4*2": "4"}))
	t.Run("keeps decimals exact", results(map[string]string{
		"0.1+0.2": "0.3", "5-0.": "5", "1.10*2": "2.2", "9999999999999999*9999999999999999": "99999999999999980000000000000001",
	}))
	t.Run("divides to 20 decimal places", results(map[string]string{
		"1/3": "0.33333333333333333333", "2/3": "0.66666666666666666667",
	}))
	t.Run("applies signs", results(map[string]string{"-5-2-1": "-8", "5*(-3)": "-15", "5+(+2)": "7", "--5": "5", "-0": "0"}))
	t.Run("evaluates parentheses first", results(map[string]string{"(5-8)*10": "-30", "((2+3))*4": "20"}))
	t.Run("divides zero and by tiny numbers", results(map[string]string{"0/5": "0", "1/0.0000000000000000000000001": "10000000000000000000000000"}))
	// nested wraps 1 in the given number of parentheses.
	nested := func(depth int) string { return strings.Repeat("(", depth) + "1" + strings.Repeat(")", depth) }
	t.Run("accepts 32 nested parentheses", results(map[string]string{nested(32): "1"}))
	t.Run("counts only parentheses open at once", results(map[string]string{strings.Repeat("(1)+", 40) + nested(32): "41"}))
	t.Run("ignores spaces", results(map[string]string{" 1 + 2 ": "3"}))

	t.Run("rejects", func(t *testing.T) {
		for name, tc := range map[string]struct {
			expression, code string
			position         int // -1 for none
		}{
			"nothing":                 {"", "INCOMPLETE_EXPRESSION", -1},
			"a trailing operator":     {"5+", "INCOMPLETE_EXPRESSION", -1},
			"a doubled operator":      {"5**3", "UNEXPECTED_TOKEN", 2},
			"a word":                  {"cheese", "UNEXPECTED_TOKEN", 0},
			"a lone point":            {".", "UNEXPECTED_TOKEN", 0},
			"a second point":          {"1.2.3", "UNEXPECTED_TOKEN", 3},
			"two numbers":             {"1 2", "UNEXPECTED_TOKEN", 2},
			"implicit product":        {"2(3)", "UNEXPECTED_TOKEN", 1},
			"an unclosed parenthesis": {"(1+2", "UNBALANCED_PARENS", 4},
			"a stray parenthesis":     {"1+2)", "UNBALANCED_PARENS", 3},
			"33 nested parentheses":   {nested(33), "NESTING_TOO_DEEP", 32},
			"33 unclosed parentheses": {strings.Repeat("(", 33), "NESTING_TOO_DEEP", 32},
			"33 levels with signs":    {strings.Repeat("-(", 33) + "1", "NESTING_TOO_DEEP", 65},
			"division by zero":        {"5/0", "DIVISION_BY_ZERO", -1},
			"a zero subexpression":    {"1/(2-2)", "DIVISION_BY_ZERO", -1},
			"zero by zero":            {"0/0", "DIVISION_BY_ZERO", -1},
			"a decimal zero":          {"5/0.000", "DIVISION_BY_ZERO", -1},
			"a negative zero":         {"5/-0", "DIVISION_BY_ZERO", -1},
			"a zero deeper inside":    {"1+(2/(3*0))*4", "DIVISION_BY_ZERO", -1},
		} {
			t.Run(name, func(t *testing.T) {
				_, err := domain.Evaluate(tc.expression)

				var got *domain.Error
				if !errors.As(err, &got) || got.Code != tc.code {
					t.Fatalf("err = %v, want %s", err, tc.code)
				}
				position, ok := got.ErrorPosition()
				if ok != (tc.position >= 0) || (ok && position != tc.position) {
					t.Errorf("position = %d %v, want %d", position, ok, tc.position)
				}
			})
		}
	})
}
