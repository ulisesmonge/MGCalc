// Package calculator implements the arithmetic, independently of any transport.
package calculator

import "math"

// Operation identifies an arithmetic operation.
type Operation string

const (
	Add        Operation = "add"
	Subtract   Operation = "subtract"
	Multiply   Operation = "multiply"
	Divide     Operation = "divide"
	Power      Operation = "power"
	SquareRoot Operation = "sqrt"
	Percentage Operation = "percentage"
)

// Valid reports whether op is a supported operation.
func (op Operation) Valid() bool {
	return op.OperandCount() > 0
}

// OperandCount returns how many operands op takes, or 0 if op is not supported.
func (op Operation) OperandCount() int {
	switch op {
	case Add, Subtract, Multiply, Divide, Power, Percentage:
		return 2
	case SquareRoot:
		return 1
	default:
		return 0
	}
}

// Calculate applies op to its operands. A nil error guarantees a finite result.
func Calculate(op Operation, operands ...float64) (float64, error) {
	if !op.Valid() {
		return 0, ErrUnknownOperation
	}
	if len(operands) != op.OperandCount() {
		return 0, ErrOperandCount
	}
	if op == SquareRoot {
		return squareRoot(operands[0])
	}
	return calculateBinary(op, operands[0], operands[1])
}

func squareRoot(a float64) (float64, error) {
	if a < 0 {
		return 0, ErrNegativeSquareRoot
	}
	return finite(math.Sqrt(a))
}

func calculateBinary(op Operation, a, b float64) (float64, error) {
	var result float64

	switch op {
	case Add:
		result = a + b
	case Subtract:
		result = a - b
	case Multiply:
		result = a * b
	case Divide:
		if b == 0 {
			return 0, ErrDivisionByZero
		}
		result = a / b
	case Power:
		if a == 0 && b < 0 {
			// 0^-n is 1 / 0^n.
			return 0, ErrDivisionByZero
		}
		result = math.Pow(a, b)
		// math.Pow returns NaN for a negative base with a fractional exponent,
		// even for odd roots, such as the cube root of -8, which are real.
		if math.IsNaN(result) {
			return 0, ErrUndefinedResult
		}
	case Percentage:
		result = a * b / 100
		if math.IsInf(result, 0) {
			// The product can overflow even when the percentage itself fits.
			result = a / 100 * b
		}
	}
	return finite(result)
}

// finite rejects results that JSON cannot represent.
func finite(result float64) (float64, error) {
	if math.IsInf(result, 0) || math.IsNaN(result) {
		return 0, ErrResultOutOfRange
	}
	if result == 0 {
		// Floating point has a negative zero, which would be shown as "-0".
		return 0, nil
	}
	return result, nil
}
