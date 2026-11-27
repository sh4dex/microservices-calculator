package domain

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/shopspring/decimal"
)

const (
	maxDepth = 32
	rootSign = "√"
)

// parser reads the expression left to right by precedence climbing. Callers
// bound the length, which also bounds the recursion.
type parser struct {
	input string
	at    int
	depth int // parentheses currently open
}

func parse(input string) (node, error) {
	p := &parser{input: input}
	parsed, err := p.all()
	var failed *Error
	if errors.As(err, &failed) && failed.pos > 0 {
		// Positions are found in bytes and reported in characters.
		failed.pos = utf8.RuneCountInString(input[:failed.pos-1]) + 1
	}
	return parsed, err
}

func (p *parser) all() (node, error) {
	parsed, err := p.expression(1)
	if err != nil {
		return nil, err
	}
	switch p.peek() {
	case 0:
		if p.at == len(p.input) {
			return parsed, nil
		}
	case ')':
		return nil, unbalanced(p.at)
	}
	return nil, unexpected(p.at)
}

// peek skips spaces and returns the next byte, or 0 at the end.
func (p *parser) peek() byte {
	for p.at < len(p.input) && p.input[p.at] == ' ' {
		p.at++
	}
	if p.at == len(p.input) {
		return 0
	}
	return p.input[p.at]
}

// expression parses operators of at least the given precedence.
func (p *parser) expression(precedence int) (node, error) {
	left, err := p.operand()
	if err != nil {
		return nil, err
	}
	for {
		symbol := p.peek()
		op, found := binary[symbol]
		if !found || op.precedence < precedence {
			return left, nil
		}
		p.at++
		// One level higher on the right makes operators left associative.
		right, err := p.expression(op.precedence + 1)
		if err != nil {
			return nil, err
		}
		left = operation{op, left, right, symbol == '+' || symbol == '-'}
	}
}

// operand is a power with any signs in front of it.
func (p *parser) operand() (node, error) {
	c := p.peek()
	if c != '-' && c != '+' {
		return p.power()
	}
	p.at++
	of, err := p.operand()
	if err != nil || c == '+' {
		return of, err
	}
	return negation{of}, nil
}

func (p *parser) power() (node, error) {
	base, err := p.root()
	if err != nil || p.peek() != '^' {
		return base, err
	}
	p.at++
	// The exponent may be signed or itself a power: right associative.
	exponent, err := p.operand()
	if err != nil {
		return nil, err
	}
	return exponentiation{base, exponent}, nil
}

func (p *parser) root() (node, error) {
	p.peek()
	if !strings.HasPrefix(p.input[p.at:], rootSign) {
		return p.percentage()
	}
	p.at += len(rootSign)
	next := p.root
	if c := p.peek(); c == '-' || c == '+' {
		next = p.operand
	}
	of, err := next()
	if err != nil {
		return nil, err
	}
	return root{of}, nil
}

func (p *parser) percentage() (node, error) {
	value, err := p.primary()
	if err != nil || p.peek() != '%' {
		return value, err
	}
	p.at++
	return percent{value}, nil
}

func (p *parser) primary() (node, error) {
	switch c := p.peek(); {
	case c == '(':
		return p.parenthesised()
	case isDigit(c):
		return p.number()
	case p.at == len(p.input):
		return nil, errIncomplete
	default:
		return nil, unexpected(p.at)
	}
}

func (p *parser) parenthesised() (node, error) {
	if p.depth == maxDepth {
		return nil, tooDeep(p.at)
	}
	p.at++
	p.depth++
	inner, err := p.expression(1)
	p.depth--
	if err != nil {
		return nil, err
	}
	switch p.peek() {
	case ')':
		p.at++
		return group{inner}, nil
	case 0:
		if p.at == len(p.input) {
			return nil, unbalanced(p.at)
		}
	}
	return nil, unexpected(p.at)
}

// number reads digits with an optional point and fraction: "5", "5.", "5.25".
func (p *parser) number() (node, error) {
	start := p.at
	p.digits()
	if p.at < len(p.input) && p.input[p.at] == '.' {
		p.at++
		p.digits()
	}
	value, err := decimal.NewFromString(p.input[start:p.at])
	if err != nil {
		return nil, unexpected(start)
	}
	return number{value}, nil
}

func (p *parser) digits() {
	for p.at < len(p.input) && isDigit(p.input[p.at]) {
		p.at++
	}
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
