// Package calc implements the arithmetic operations offered by the service.
package calc

import (
	"errors"
	"fmt"
	"math"
)

// Operation identifies an arithmetic operation.
type Operation string

const (
	Add      Operation = "add"
	Subtract Operation = "subtract"
	Multiply Operation = "multiply"
	Divide   Operation = "divide"
)

var (
	// ErrDivisionByZero is returned when dividing by zero (REQ-005).
	ErrDivisionByZero = errors.New("division by zero")
	// ErrUnknownOperation is returned for operations other than the four supported ones (REQ-006).
	ErrUnknownOperation = errors.New("unknown operation")
	// ErrNotFinite is returned when an operand or the result is NaN or infinite (REQ-007).
	ErrNotFinite = errors.New("operand or result is not a finite number")
)

// Evaluate applies op to a and b.
func Evaluate(op Operation, a, b float64) (float64, error) {
	if !isFinite(a) || !isFinite(b) {
		return 0, ErrNotFinite
	}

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
		return 0, fmt.Errorf("%w: %q", ErrUnknownOperation, op)
	}

	if !isFinite(result) {
		return 0, ErrNotFinite
	}
	return result, nil
}

func isFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}
