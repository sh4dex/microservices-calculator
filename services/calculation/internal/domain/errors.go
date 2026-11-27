// Package domain parses and evaluates arithmetic expressions.
package domain

// Error is a failure the caller can show to the user.
type Error struct {
	Code    string
	Message string
	// pos is the byte offset plus one, so the zero value means "no position".
	pos int
}

func (e *Error) Error() string     { return e.Message }
func (e *Error) ErrorCode() string { return e.Code }

// ErrorPosition is the byte offset in the expression the error points at, if any.
func (e *Error) ErrorPosition() (int, bool) { return e.pos - 1, e.pos > 0 }

// ErrDivisionByZero is returned when a divisor evaluates to zero.
var ErrDivisionByZero = &Error{Code: "DIVISION_BY_ZERO", Message: "Cannot divide by zero"}

// Maths failures of powers and roots.
var (
	ErrNegativeSqrt    = &Error{Code: "NEGATIVE_SQRT", Message: "Cannot take the square root of a negative number"}
	ErrUndefinedResult = &Error{Code: "UNDEFINED_RESULT", Message: "This result is not a real number"}
	ErrResultTooLarge  = &Error{Code: "RESULT_TOO_LARGE", Message: "The result is too large"}
)

func unexpected(at int) *Error {
	return &Error{Code: "UNEXPECTED_TOKEN", Message: "Unexpected character", pos: at + 1}
}

func unbalanced(at int) *Error {
	return &Error{Code: "UNBALANCED_PARENS", Message: "Unbalanced parentheses", pos: at + 1}
}

func tooDeep(at int) *Error {
	return &Error{Code: "NESTING_TOO_DEEP", Message: "Too many nested parentheses", pos: at + 1}
}

var errIncomplete = &Error{Code: "INCOMPLETE_EXPRESSION", Message: "The expression is incomplete"}
