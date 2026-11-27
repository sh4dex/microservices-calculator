package domain

import (
	"strings"

	"github.com/shopspring/decimal"
)

// maxResultDigits is the longest result worth sending.
const maxResultDigits = 1000

func countDigits(number string) int {
	return len(number) - strings.Count(number, "-") - strings.Count(number, ".")
}

// node is a parsed expression.
type node interface {
	eval() (decimal.Decimal, error)
}

type number struct{ value decimal.Decimal }

func (n number) eval() (decimal.Decimal, error) { return n.value, nil }

type negation struct{ of node }

func (n negation) eval() (decimal.Decimal, error) {
	value, err := n.of.eval()
	return value.Neg(), err
}

type root struct{ of node }

func (r root) eval() (decimal.Decimal, error) {
	value, err := r.of.eval()
	if err != nil {
		return value, err
	}
	return squareRoot(value)
}

type percent struct{ of node }

func (p percent) eval() (decimal.Decimal, error) {
	value, err := p.of.eval()
	return value.Shift(-2), err
}

// group keeps a parenthesised percent from counting as a share of a left side.
type group struct{ node }

type exponentiation struct{ base, exponent node }

func (e exponentiation) eval() (decimal.Decimal, error) {
	base, err := e.base.eval()
	if err != nil {
		return base, err
	}
	exponent, err := e.exponent.eval()
	if err != nil {
		return exponent, err
	}
	return power(base, exponent)
}

type operation struct {
	operator    operator
	left, right node
	// additive operators read a bare percent on the right as a share of the left.
	additive bool
}

func (o operation) eval() (decimal.Decimal, error) {
	left, err := o.left.eval()
	if err != nil {
		return left, err
	}
	right, err := o.right.eval()
	if err != nil {
		return right, err
	}
	if _, bare := o.right.(percent); bare && o.additive {
		right = left.Mul(right)
	}
	return o.operator.apply(left, right)
}

// Evaluate returns the result of an expression written with + - * / ^ √ % ( ).
func Evaluate(expression string) (string, error) {
	parsed, err := parse(expression)
	if err != nil {
		return "", err
	}
	value, err := parsed.eval()
	if err != nil {
		return "", err
	}
	result := value.String()
	if countDigits(result) > maxResultDigits {
		return "", ErrResultTooLarge
	}
	return result, nil
}
