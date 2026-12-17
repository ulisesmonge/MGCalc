package calculator

import "errors"

var (
	ErrUnknownOperation   = errors.New("unknown operation")
	ErrOperandCount       = errors.New("wrong number of operands")
	ErrDivisionByZero     = errors.New("division by zero")
	ErrNegativeSquareRoot = errors.New("square root of a negative number")
	ErrUndefinedResult    = errors.New("undefined result")
	ErrResultOutOfRange   = errors.New("result out of range")
)
