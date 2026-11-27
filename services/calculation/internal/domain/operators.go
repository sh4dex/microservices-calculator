package domain

import "github.com/shopspring/decimal"

const divisionPrecision = 20

type operator struct {
	precedence int
	apply      func(left, right decimal.Decimal) (decimal.Decimal, error)
}

// binary is the registry of binary operators: a new one is a new entry.
var binary = map[byte]operator{
	'+': {1, func(l, r decimal.Decimal) (decimal.Decimal, error) { return l.Add(r), nil }},
	'-': {1, func(l, r decimal.Decimal) (decimal.Decimal, error) { return l.Sub(r), nil }},
	'*': {2, func(l, r decimal.Decimal) (decimal.Decimal, error) { return l.Mul(r), nil }},
	'/': {2, func(l, r decimal.Decimal) (decimal.Decimal, error) {
		// DivRound panics on a zero divisor.
		if r.IsZero() {
			return r, ErrDivisionByZero
		}
		return l.DivRound(r, divisionPrecision), nil
	}},
}
