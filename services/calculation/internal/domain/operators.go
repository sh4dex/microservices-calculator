package domain

import "github.com/shopspring/decimal"

const divisionPrecision = 20

type operator struct {
	name       string // the stable name analytics counts it by
	precedence int
	apply      func(left, right decimal.Decimal) (decimal.Decimal, error)
}

// binary is the registry of left associative operators: a new one is a new entry.
// "^" binds tighter than a sign and associates to the right, so the parser has it.
var binary = map[byte]operator{
	'+': {"plus", 1, func(l, r decimal.Decimal) (decimal.Decimal, error) { return l.Add(r), nil }},
	'-': {"minus", 1, func(l, r decimal.Decimal) (decimal.Decimal, error) { return l.Sub(r), nil }},
	'*': {"multiplication", 2, func(l, r decimal.Decimal) (decimal.Decimal, error) { return l.Mul(r), nil }},
	'/': {"division", 2, divide},
}

func divide(l, r decimal.Decimal) (decimal.Decimal, error) {
	// DivRound panics on a zero divisor.
	if r.IsZero() {
		return r, ErrDivisionByZero
	}
	// Without its trailing zeros a quotient looks 20 places long to the power limit.
	quotient, err := decimal.NewFromString(l.DivRound(r, placesFor(l, r)).String())
	if err != nil {
		// Only a quotient with more decimal places than can be read back fails.
		return r, ErrResultTooLarge
	}
	return quotient, nil
}

// placesFor returns the decimal places that give a quotient 20 significant
// digits when it is below 1, and 20 places otherwise.
func placesFor(l, r decimal.Decimal) int32 {
	lead := leadingPower(l) - leadingPower(r)
	// The quotient starts one place lower when l has the smaller leading digits.
	if l.Abs().Shift(-leadingPower(l)).LessThan(r.Abs().Shift(-leadingPower(r))) {
		lead--
	}
	return max(divisionPrecision, divisionPrecision-1-lead)
}

// leadingPower is the power of ten of the first digit.
func leadingPower(value decimal.Decimal) int32 {
	return int32(value.NumDigits()) + value.Exponent() - 1
}
