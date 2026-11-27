package domain_test

import (
	"errors"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/sh4dex/microservices-calculator/services/calculation/internal/domain"
)

func TestEvaluate(t *testing.T) {
	results := func(cases map[string]string) func(*testing.T) {
		return func(t *testing.T) {
			for expression, want := range cases {
				t.Run(expression, func(t *testing.T) {
					got, _, err := domain.Evaluate(expression)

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
	t.Run("keeps 20 significant digits of a quotient below 1", results(map[string]string{
		"1/3^60": "0.00000000000000000000000000002358982487592572857", "-1/3^60": "-0.00000000000000000000000000002358982487592572857", "3^-60": "0.00000000000000000000000000002358982487592572857",
		"1/300": "0.0033333333333333333333", "2/300": "0.0066666666666666666667", "0/3^60": "0",
	}))
	t.Run("recovers from a tiny quotient", results(map[string]string{"1/3^60*3^60": "0.99999999999999999999532480091909243508112225257"}))
	t.Run("raises to whole powers exactly", results(map[string]string{
		"2^10": "1024", "2^3^2": "512", "1.1^2": "1.21", "2^-2": "0.25", "0^0": "1", "(-2)^3": "-8", "1^999999999": "1", "(-1)^1000001": "-1",
		"10^999": "1" + strings.Repeat("0", 999),
	}))
	t.Run("reuses a power longer than float64 can hold", func(t *testing.T) {
		got, _, err := domain.Evaluate("(9^999)^1-9^999")

		if err != nil || got != "0" {
			t.Errorf("got %q, %v", got, err)
		}
	})
	t.Run("raises a quotient like any number", results(map[string]string{"(4/2)^60": "1152921504606846976", "(2/2)^999": "1"}))
	t.Run("accepts a result of 1000 digits", results(map[string]string{"10^500*10^499": "1" + strings.Repeat("0", 999)}))
	t.Run("rejects a tower of powers within a second", func(t *testing.T) {
		start := time.Now()

		_, _, err := domain.Evaluate("9^9^9")

		if !errors.Is(err, domain.ErrResultTooLarge) || time.Since(start) > time.Second {
			t.Errorf("err = %v after %v", err, time.Since(start))
		}
	})
	t.Run("rejects a long chain on a huge number within a second", func(t *testing.T) {
		chain := "9^999" + strings.Repeat("*9^999", 90) + strings.Repeat("/7", 270)
		start := time.Now()

		_, _, err := domain.Evaluate(chain)

		if !errors.Is(err, domain.ErrResultTooLarge) || time.Since(start) > time.Second {
			t.Errorf("err = %v after %v", err, time.Since(start))
		}
	})
	t.Run("comes back from a large intermediate value", results(map[string]string{"9^999*9^999*9^999/9^999/9^999-9^999": "0"}))
	t.Run("raises before applying a minus", results(map[string]string{"-2^2": "-4", "(-2)^2": "4"}))
	t.Run("raises to fractional powers", results(map[string]string{"4^0.5": "2", "-8^0.5": "-2.8284271247461903", "0^0.5": "0"}))
	t.Run("takes square roots", results(map[string]string{"√9": "3", "√0": "0", "√2.25": "1.5", "√√16": "2", "-√9": "-3", "√(5+4)*2": "6", "√4^3": "8"}))
	t.Run("reads percent as a share of the left side of + and -", results(map[string]string{
		"50+10%": "55", "50-10%": "45", "2*3+10%": "6.6", "50+10%+10%": "60.5", "(50+10%)*2": "110",
	}))
	t.Run("reads percent elsewhere as hundredths", results(map[string]string{
		"10%": "0.1", "50*10%": "5", "50/10%": "500", "50+10%*2": "50.2", "50+(10%)": "50.1", "50+-10%": "49.9", "(5+5)%": "0.1",
	}))
	t.Run("ignores spaces", results(map[string]string{" 1 + 2 ": "3"}))

	t.Run("rejects", func(t *testing.T) {
		for name, tc := range map[string]struct {
			expression, code string
			position         int // -1 for none
		}{
			"nothing":                        {"", "INCOMPLETE_EXPRESSION", -1},
			"a trailing operator":            {"5+", "INCOMPLETE_EXPRESSION", -1},
			"a doubled operator":             {"5**3", "UNEXPECTED_TOKEN", 2},
			"a word":                         {"cheese", "UNEXPECTED_TOKEN", 0},
			"a lone point":                   {".", "UNEXPECTED_TOKEN", 0},
			"a second point":                 {"1.2.3", "UNEXPECTED_TOKEN", 3},
			"two numbers":                    {"1 2", "UNEXPECTED_TOKEN", 2},
			"implicit product":               {"2(3)", "UNEXPECTED_TOKEN", 1},
			"an unclosed parenthesis":        {"(1+2", "UNBALANCED_PARENS", 4},
			"a stray parenthesis":            {"1+2)", "UNBALANCED_PARENS", 3},
			"33 nested parentheses":          {nested(33), "NESTING_TOO_DEEP", 32},
			"33 unclosed parentheses":        {strings.Repeat("(", 33), "NESTING_TOO_DEEP", 32},
			"33 levels with signs":           {strings.Repeat("-(", 33) + "1", "NESTING_TOO_DEEP", 65},
			"zero to a negative power":       {"0^-1", "DIVISION_BY_ZERO", -1},
			"zero to a negative fraction":    {"0^-0.5", "DIVISION_BY_ZERO", -1},
			"a negative square root":         {"√-4", "NEGATIVE_SQRT", -1},
			"a fraction of a negative power": {"(-8)^0.5", "UNDEFINED_RESULT", -1},
			"a tower of powers":              {"9^9^9", "RESULT_TOO_LARGE", -1},
			"1001 digits":                    {"10^1001", "RESULT_TOO_LARGE", -1},
			"a huge negative power":          {"9^-999999999", "RESULT_TOO_LARGE", -1},
			"a long fraction":                {"0.5^999999999", "RESULT_TOO_LARGE", -1},
			"an exponent beyond integers":    {"2^99999999999999999999", "RESULT_TOO_LARGE", -1},
			"a power of a large power":       {"(9^999)^999", "RESULT_TOO_LARGE", -1},
			"exactly 1001 digits":            {"10^1000", "RESULT_TOO_LARGE", -1},
			"a fractional power overflow":    {"(10^999)^1.5", "RESULT_TOO_LARGE", -1},
			"a root beyond the range":        {"√(10^999)", "RESULT_TOO_LARGE", -1},
			"a doubled percent":              {"10%%", "UNEXPECTED_TOKEN", 3},
			"a leading percent":              {"%5", "UNEXPECTED_TOKEN", 0},
			"a number after percent":         {"10%5", "UNEXPECTED_TOKEN", 3},
			"a root of nothing":              {"√", "INCOMPLETE_EXPRESSION", -1},
			"a trailing power":               {"2^", "INCOMPLETE_EXPRESSION", -1},
			"characters after a root":        {"√9)", "UNBALANCED_PARENS", 2},
			"a product over 1000 digits":     {"10^500*10^500", "RESULT_TOO_LARGE", -1},
			"a negative result over 1000":    {"-10^500*10^500", "RESULT_TOO_LARGE", -1},
			"many large factors":             {strings.Repeat("9^999*", 41) + "9", "RESULT_TOO_LARGE", -1},
			"a quotient over 1000 digits":    {"1/10^500/10^500", "RESULT_TOO_LARGE", -1},
			"a quotient beyond decimals":     {"1" + strings.Repeat("/9^999", 11), "RESULT_TOO_LARGE", -1},
			"a root of a number below float": {"√(0.1^400)", "RESULT_TOO_LARGE", -1},
			"a root of a subnormal number":   {"√(0.1^320)", "RESULT_TOO_LARGE", -1},
			"a power of a number below it":   {"(0.1^400)^0.5", "RESULT_TOO_LARGE", -1},
			"a fractional power below float": {"0.5^10000.5", "RESULT_TOO_LARGE", -1},
			"a negative power of a huge one": {"(10^999)^-0.5", "RESULT_TOO_LARGE", -1},
			"division by zero":               {"5/0", "DIVISION_BY_ZERO", -1},
			"a zero subexpression":           {"1/(2-2)", "DIVISION_BY_ZERO", -1},
			"zero by zero":                   {"0/0", "DIVISION_BY_ZERO", -1},
			"a decimal zero":                 {"5/0.000", "DIVISION_BY_ZERO", -1},
			"a negative zero":                {"5/-0", "DIVISION_BY_ZERO", -1},
			"a zero deeper inside":           {"1+(2/(3*0))*4", "DIVISION_BY_ZERO", -1},
		} {
			t.Run(name, func(t *testing.T) {
				_, _, err := domain.Evaluate(tc.expression)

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

func TestEvaluateCountsOperators(t *testing.T) {
	for expression, want := range map[string]map[string]int{
		"5":                {},
		"-5-2-1":           {"negation": 1, "minus": 2},
		"5-3-1":            {"minus": 2},
		"(5-8)*10":         {"minus": 1, "multiplication": 1},
		"50+10%":           {"plus": 1, "percentage": 1},
		"8/4/2":            {"division": 2},
		"√√16^2":           {"sqrt": 2, "power": 1},
		"--5":              {"negation": 2},
		"+5+(+2)":          {"plus": 1},
		"((1))":            {},
		"(10%)+5*-(2^-√4)": {"percentage": 1, "plus": 1, "multiplication": 1, "negation": 2, "power": 1, "sqrt": 1},
	} {
		t.Run(expression, func(t *testing.T) {
			_, got, err := domain.Evaluate(expression)

			if err != nil || !maps.Equal(got, want) {
				t.Errorf("got %v, %v; want %v", got, err, want)
			}
		})
	}
}
