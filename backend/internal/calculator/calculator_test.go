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

		{"power", Power, 2, 10, 1024},
		{"power with negative exponent", Power, 2, -1, 0.5},
		{"power with fractional exponent", Power, 4, 0.5, 2},
		{"power with negative base, odd exponent", Power, -2, 3, -8},
		{"power with negative base, even exponent", Power, -2, 2, 4},
		{"power with zero exponent", Power, 5, 0, 1},
		{"zero to the power of zero", Power, 0, 0, 1},
		{"zero to a positive power", Power, 0, 5, 0},

		{"percentage", Percentage, 20, 50, 10},
		{"percentage of zero", Percentage, 20, 0, 0},
		{"zero percent", Percentage, 0, 50, 0},
		{"percentage above 100", Percentage, 150, 50, 75},
		{"negative percentage", Percentage, -20, 50, -10},
		{"decimal percentage", Percentage, 12.5, 80, 10},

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

func TestSquareRoot(t *testing.T) {
	tests := []struct {
		name    string
		a, want float64
	}{
		{"perfect square", 9, 3},
		{"irrational", 2, math.Sqrt2},
		{"decimal", 0.25, 0.5},
		{"zero", 0, 0},
		{"negative zero", math.Copysign(0, -1), 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Calculate(SquareRoot, tt.a)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !almostEqual(got, tt.want) || math.Signbit(got) {
				t.Errorf("Calculate(sqrt, %v) = %v, want %v", tt.a, got, tt.want)
			}
		})
	}

	t.Run("negative number", func(t *testing.T) {
		if _, err := Calculate(SquareRoot, -1); !errors.Is(err, ErrNegativeSquareRoot) {
			t.Errorf("got error %v, want %v", err, ErrNegativeSquareRoot)
		}
	})
}

func TestPercentageSurvivesIntermediateOverflow(t *testing.T) {
	// The product is 1e310, but the result fits.
	got, err := Calculate(Percentage, 1e200, 1e110)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(got/1e308-1) > 1e-12 {
		t.Errorf("got %v, want 1e308", got)
	}
}

func TestOperandCount(t *testing.T) {
	tests := []struct {
		op   Operation
		want int
	}{
		{Add, 2}, {Subtract, 2}, {Multiply, 2}, {Divide, 2},
		{Power, 2}, {Percentage, 2}, {SquareRoot, 1}, {"modulo", 0},
	}
	for _, tt := range tests {
		if got := tt.op.OperandCount(); got != tt.want {
			t.Errorf("%q.OperandCount() = %d, want %d", tt.op, got, tt.want)
		}
	}

	for _, operands := range [][]float64{nil, {1}, {1, 2, 3}} {
		if _, err := Calculate(Add, operands...); !errors.Is(err, ErrOperandCount) {
			t.Errorf("add with %d operands: got error %v, want %v", len(operands), err, ErrOperandCount)
		}
	}
	if _, err := Calculate(SquareRoot, 4, 9); !errors.Is(err, ErrOperandCount) {
		t.Errorf("sqrt with 2 operands: got error %v, want %v", err, ErrOperandCount)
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
		{"zero to a negative power", Power, 0, -1, ErrUndefinedResult},
		{"negative zero to a negative power", Power, math.Copysign(0, -1), -1, ErrUndefinedResult},
		{"negative base, fractional exponent", Power, -8, 0.5, ErrUndefinedResult},
		{"power overflow", Power, 10, 309, ErrResultOutOfRange},
		{"negative power overflow", Power, -10, 309, ErrResultOutOfRange},
		{"percentage overflow", Percentage, 1e308, 1e308, ErrResultOutOfRange},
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
