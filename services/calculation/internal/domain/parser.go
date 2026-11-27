package domain

import "github.com/shopspring/decimal"

const maxDepth = 32

// parser reads the expression left to right by precedence climbing. Callers
// bound the length, which also bounds the recursion.
type parser struct {
	input string
	at    int
	depth int // parentheses currently open
}

func parse(input string) (node, error) {
	p := &parser{input: input}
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
		op, found := binary[p.peek()]
		if !found || op.precedence < precedence {
			return left, nil
		}
		p.at++
		// One level higher on the right makes operators left associative.
		right, err := p.expression(op.precedence + 1)
		if err != nil {
			return nil, err
		}
		left = operation{op, left, right}
	}
}

func (p *parser) operand() (node, error) {
	switch c := p.peek(); {
	case c == '-' || c == '+':
		p.at++
		of, err := p.operand()
		if err != nil || c == '+' {
			return of, err
		}
		return negation{of}, nil
	case c == '(':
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
			return inner, nil
		case 0:
			if p.at == len(p.input) {
				return nil, unbalanced(p.at)
			}
		}
		return nil, unexpected(p.at)
	case isDigit(c):
		return p.number()
	case p.at == len(p.input):
		return nil, errIncomplete
	default:
		return nil, unexpected(p.at)
	}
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
