package calc

import (
	"errors"
	"math"
	"testing"
)

// REQ-001 – REQ-004
func TestEvaluate(t *testing.T) {
	tests := []struct {
		name string
		op   Operation
		a, b float64
		want float64
	}{
		{"REQ-001 add positive", Add, 2, 3, 5},
		{"REQ-001 add negative", Add, -2, -3, -5},
		{"REQ-001 add fractions", Add, 0.5, 0.25, 0.75},
		{"REQ-002 subtract", Subtract, 10, 4, 6},
		{"REQ-002 subtract to negative", Subtract, 4, 10, -6},
		{"REQ-003 multiply", Multiply, 6, 7, 42},
		{"REQ-003 multiply by zero", Multiply, 6, 0, 0},
		{"REQ-004 divide", Divide, 10, 4, 2.5},
		{"REQ-004 divide negative", Divide, -9, 3, -3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Evaluate(tt.op, tt.a, tt.b)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Evaluate(%s, %v, %v) = %v, want %v", tt.op, tt.a, tt.b, got, tt.want)
			}
		})
	}
}

// REQ-005
func TestEvaluateDivisionByZero(t *testing.T) {
	_, err := Evaluate(Divide, 1, 0)
	if !errors.Is(err, ErrDivisionByZero) {
		t.Errorf("got error %v, want %v", err, ErrDivisionByZero)
	}
}

// REQ-006
func TestEvaluateUnknownOperation(t *testing.T) {
	_, err := Evaluate("modulo", 1, 2)
	if !errors.Is(err, ErrUnknownOperation) {
		t.Errorf("got error %v, want %v", err, ErrUnknownOperation)
	}
}

// REQ-007
func TestEvaluateNotFinite(t *testing.T) {
	tests := []struct {
		name string
		op   Operation
		a, b float64
	}{
		{"NaN operand", Add, math.NaN(), 1},
		{"infinite operand", Add, math.Inf(1), 1},
		{"overflowing result", Multiply, math.MaxFloat64, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Evaluate(tt.op, tt.a, tt.b)
			if !errors.Is(err, ErrNotFinite) {
				t.Errorf("got error %v, want %v", err, ErrNotFinite)
			}
		})
	}
}
