package calculator

import (
	"errors"
	"math"
	"testing"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		name string
		op   Operation
		a, b float64
		want float64
	}{
		{"add positives", Add, 5, 3, 8},
		{"add negatives", Add, -5, -3, -8},
		{"add opposite signs", Add, -5, 3, -2},
		{"add zero", Add, 5, 0, 5},
		{"add decimals", Add, 0.1, 0.2, 0.3},

		{"subtract positives", Subtract, 5, 3, 2},
		{"subtract to negative", Subtract, 3, 5, -2},
		{"subtract a negative", Subtract, 5, -3, 8},
		{"subtract zero", Subtract, 5, 0, 5},
		{"subtract decimals", Subtract, 0.3, 0.1, 0.2},

		{"multiply positives", Multiply, 5, 3, 15},
		{"multiply opposite signs", Multiply, -5, 3, -15},
		{"multiply negatives", Multiply, -5, -3, 15},
		{"multiply by zero", Multiply, 5, 0, 0},
		{"multiply decimals", Multiply, 1.1, 1.1, 1.21},

		{"divide exactly", Divide, 10, 4, 2.5},
		{"divide opposite signs", Divide, -10, 4, -2.5},
		{"divide negatives", Divide, -10, -4, 2.5},
		{"divide zero", Divide, 0, 5, 0},
		{"divide periodic", Divide, 1, 3, 0.3333333333333333},
		{"divide decimals", Divide, 0.3, 0.1, 3},

		{"largest finite value", Add, math.MaxFloat64, 0, math.MaxFloat64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Calculate(tt.op, tt.a, tt.b)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !almostEqual(got, tt.want) {
				t.Errorf("Calculate(%q, %v, %v) = %v, want %v", tt.op, tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestCalculateNeverReturnsNegativeZero(t *testing.T) {
	negativeZero := math.Copysign(0, -1)
	tests := []struct {
		name string
		op   Operation
		a, b float64
	}{
		{"add", Add, negativeZero, negativeZero},
		{"subtract", Subtract, negativeZero, 0},
		{"multiply", Multiply, 0, -5},
		{"divide", Divide, 0, -5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Calculate(tt.op, tt.a, tt.b)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != 0 || math.Signbit(got) {
				t.Errorf("got %v, want positive zero", got)
			}
		})
	}
}

func TestCalculateErrors(t *testing.T) {
	tests := []struct {
		name string
		op   Operation
		a, b float64
		want error
	}{
		{"divide by zero", Divide, 5, 0, ErrDivisionByZero},
		{"divide zero by zero", Divide, 0, 0, ErrDivisionByZero},
		{"divide by negative zero", Divide, 5, math.Copysign(0, -1), ErrDivisionByZero},
		{"add overflow", Add, math.MaxFloat64, math.MaxFloat64, ErrResultOutOfRange},
		{"subtract overflow", Subtract, -math.MaxFloat64, math.MaxFloat64, ErrResultOutOfRange},
		{"multiply overflow", Multiply, 1e308, 10, ErrResultOutOfRange},
		{"divide overflow", Divide, 1e308, 0.1, ErrResultOutOfRange},
		{"not a number", Add, math.NaN(), 1, ErrResultOutOfRange},
		{"unknown operation", "modulo", 5, 3, ErrUnknownOperation},
		{"empty operation", "", 5, 3, ErrUnknownOperation},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Calculate(tt.op, tt.a, tt.b); !errors.Is(err, tt.want) {
				t.Errorf("got error %v, want %v", err, tt.want)
			}
		})
	}
}

func TestOperationValid(t *testing.T) {
	for _, op := range []Operation{Add, Subtract, Multiply, Divide} {
		if !op.Valid() {
			t.Errorf("%q should be valid", op)
		}
	}
	for _, op := range []Operation{"", "ADD", "modulo"} {
		if op.Valid() {
			t.Errorf("%q should be invalid", op)
		}
	}
}

// almostEqual tolerates the rounding inherent to binary floating point.
func almostEqual(got, want float64) bool {
	return math.Abs(got-want) <= 1e-12*math.Max(1, math.Abs(want))
}
