// Package calculator implements the arithmetic, independently of any transport.
package calculator

import "math"

// Operation identifies an arithmetic operation.
type Operation string

const (
	Add      Operation = "add"
	Subtract Operation = "subtract"
	Multiply Operation = "multiply"
	Divide   Operation = "divide"
)

// Valid reports whether op is a supported operation.
func (op Operation) Valid() bool {
	switch op {
	case Add, Subtract, Multiply, Divide:
		return true
	default:
		return false
	}
}

// Calculate applies op to a and b. A nil error guarantees a finite result.
func Calculate(op Operation, a, b float64) (float64, error) {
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
	default:
		return 0, ErrUnknownOperation
	}

	if math.IsInf(result, 0) || math.IsNaN(result) {
		return 0, ErrResultOutOfRange
	}
	if result == 0 {
		// Floating point has a negative zero, which would be shown as "-0".
		return 0, nil
	}
	return result, nil
}
