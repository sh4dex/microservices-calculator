package domain

import "github.com/shopspring/decimal"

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

type operation struct {
	operator    operator
	left, right node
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
	return o.operator.apply(left, right)
}

// Evaluate returns the result of an expression written with + - * / ( ).
func Evaluate(expression string) (string, error) {
	parsed, err := parse(expression)
	if err != nil {
		return "", err
	}
	value, err := parsed.eval()
	if err != nil {
		return "", err
	}
	return value.String(), nil
}
