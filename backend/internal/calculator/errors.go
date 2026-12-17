package calculator

import "errors"

var (
	ErrUnknownOperation = errors.New("unknown operation")
	ErrDivisionByZero   = errors.New("division by zero")
	ErrResultOutOfRange = errors.New("result out of range")
)
