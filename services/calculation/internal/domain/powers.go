package domain

import (
	"math"
	"math/big"

	"github.com/shopspring/decimal"
)

// maxPowerDigits keeps one power from taking unbounded time and memory.
const maxPowerDigits = 1000

func power(base, exponent decimal.Decimal) (decimal.Decimal, error) {
	switch {
	case base.IsZero() && exponent.IsNegative():
		return base, ErrDivisionByZero
	case exponent.IsInteger():
		return wholePower(base, exponent)
	case base.IsNegative():
		return base, ErrUndefinedResult
	}
	return fromFloat(math.Pow(base.InexactFloat64(), exponent.InexactFloat64()))
}

// wholePower is exact, except that a negative exponent divides.
func wholePower(base, exponent decimal.Decimal) (decimal.Decimal, error) {
	n := exponent.Abs().BigInt()
	if !n.IsInt64() || digitsOfPower(base, n) >= maxPowerDigits {
		return base, ErrResultTooLarge
	}
	result := decimal.NewFromInt(1)
	// Square and multiply, from the highest bit down.
	for bit := n.BitLen() - 1; bit >= 0; bit-- {
		result = result.Mul(result)
		if n.Bit(bit) == 1 {
			result = result.Mul(base)
		}
	}
	if exponent.IsNegative() {
		return divide(decimal.NewFromInt(1), result)
	}
	return result, nil
}

// digitsOfPower estimates the length of base to the n before computing it.
func digitsOfPower(base decimal.Decimal, n *big.Int) float64 {
	// base = mantissa * 2^bits, which stays finite for coefficients beyond float64.
	mantissa := new(big.Float)
	bits := new(big.Float).SetInt(base.Coefficient()).MantExp(mantissa)
	m, _ := mantissa.Float64()
	// A coefficient of 0 or 1 adds no digits.
	coefficient := max((math.Log2(math.Abs(m))+float64(bits))*math.Log10(2), 0)
	places := math.Abs(float64(base.Exponent()))
	return float64(n.Int64()) * (coefficient + places)
}

func squareRoot(value decimal.Decimal) (decimal.Decimal, error) {
	if value.IsNegative() {
		return value, ErrNegativeSqrt
	}
	return fromFloat(math.Sqrt(value.InexactFloat64()))
}

// fromFloat brings back a float64 result, which carries about 16 digits.
func fromFloat(value float64) (decimal.Decimal, error) {
	switch {
	case math.IsNaN(value):
		return decimal.Zero, ErrUndefinedResult
	case math.IsInf(value, 0):
		return decimal.Zero, ErrResultTooLarge
	}
	return decimal.NewFromFloat(value), nil
}
