package domain

import "github.com/shopspring/decimal"

const divisionPrecision = 20

type operator struct {
	precedence int
	apply      func(left, right decimal.Decimal) (decimal.Decimal, error)
}

// binary is the registry of left associative operators: a new one is a new entry.
// "^" binds tighter than a sign and associates to the right, so the parser has it.
var binary = map[byte]operator{
	'+': {1, func(l, r decimal.Decimal) (decimal.Decimal, error) { return l.Add(r), nil }},
	'-': {1, func(l, r decimal.Decimal) (decimal.Decimal, error) { return l.Sub(r), nil }},
	'*': {2, func(l, r decimal.Decimal) (decimal.Decimal, error) { return l.Mul(r), nil }},
	'/': {2, divide},
}

func divide(l, r decimal.Decimal) (decimal.Decimal, error) {
	// DivRound panics on a zero divisor.
	if r.IsZero() {
		return r, ErrDivisionByZero
	}
	// Without its trailing zeros a quotient looks 20 places long to the power limit.
	return decimal.NewFromString(l.DivRound(r, divisionPrecision).String())
}
