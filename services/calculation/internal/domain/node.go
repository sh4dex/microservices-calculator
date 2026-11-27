package domain

import (
	"strings"

	"github.com/shopspring/decimal"
)

// maxResultDigits is the longest result worth sending.
const maxResultDigits = 1000

// maxBits (about 10,000 digits) bounds the numbers worked with on the way to a
// result: a long expression on huge ones would otherwise take seconds.
const maxBits = 33_220

func countDigits(number string) int {
	return len(number) - strings.Count(number, "-") - strings.Count(number, ".")
}

// node is a parsed expression.
type node interface {
	eval() (decimal.Decimal, error)
	// count adds one for every operator in the expression.
	count(operators map[string]int)
}

type number struct{ value decimal.Decimal }

func (number) count(map[string]int) {}

func (n number) eval() (decimal.Decimal, error) { return n.value, nil }

type negation struct{ of node }

func (n negation) count(operators map[string]int) {
	operators["negation"]++
	n.of.count(operators)
}

func (n negation) eval() (decimal.Decimal, error) {
	value, err := n.of.eval()
	return value.Neg(), err
}

type root struct{ of node }

func (r root) count(operators map[string]int) {
	operators["sqrt"]++
	r.of.count(operators)
}

func (r root) eval() (decimal.Decimal, error) {
	value, err := r.of.eval()
	if err != nil {
		return value, err
	}
	return squareRoot(value)
}

type percent struct{ of node }

func (p percent) count(operators map[string]int) {
	operators["percentage"]++
	p.of.count(operators)
}

func (p percent) eval() (decimal.Decimal, error) {
	value, err := p.of.eval()
	return value.Shift(-2), err
}

// group keeps a parenthesised percent from counting as a share of a left side.
type group struct{ node }

type exponentiation struct{ base, exponent node }

func (e exponentiation) count(operators map[string]int) {
	operators["power"]++
	e.base.count(operators)
	e.exponent.count(operators)
}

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

func (o operation) count(operators map[string]int) {
	operators[o.operator.name]++
	o.left.count(operators)
	o.right.count(operators)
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
	result, err := o.operator.apply(left, right)
	if err == nil && result.Coefficient().BitLen() > maxBits {
		return result, ErrResultTooLarge
	}
	return result, err
}

// Evaluate returns the result of an expression written with + - * / ^ √ % ( ),
// and how many times each operator appears in it.
func Evaluate(expression string) (string, map[string]int, error) {
	parsed, err := parse(expression)
	if err != nil {
		return "", nil, err
	}
	value, err := parsed.eval()
	if err != nil {
		return "", nil, err
	}
	result := value.String()
	if countDigits(result) > maxResultDigits {
		return "", nil, ErrResultTooLarge
	}
	operators := map[string]int{}
	parsed.count(operators)
	return result, operators, nil
}
