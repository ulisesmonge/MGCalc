package httpapi

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/ulisesmonge/MGCalc/backend/internal/calculator"
)

// apiError is the error returned to clients.
//
// Field is set only when a specific input caused the error. Clients rely on it
// to tell field errors, which move focus to the input, from general errors,
// which are announced as an alert.
type apiError struct {
	status  int
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

var (
	errInvalidJSON = &apiError{
		status: http.StatusBadRequest, Code: "INVALID_JSON",
		Message: "The request body must be a single valid JSON object with only operation and operands.",
	}
	errInvalidOperation = &apiError{
		status: http.StatusBadRequest, Code: "INVALID_OPERATION", Field: "operation",
		Message: "Operation must be one of: add, subtract, multiply, divide, power, sqrt, percentage.",
	}
	errNotFound = &apiError{
		status: http.StatusNotFound, Code: "NOT_FOUND",
		Message: "The requested resource does not exist.",
	}
	errMethodNotAllowed = &apiError{
		status: http.StatusMethodNotAllowed, Code: "METHOD_NOT_ALLOWED",
		Message: "This method is not allowed for the requested resource.",
	}
	errBodyTooLarge = &apiError{
		status: http.StatusRequestEntityTooLarge, Code: "BODY_TOO_LARGE",
		Message: "The request body must not exceed 1 KB.",
	}
	errUnsupportedMediaType = &apiError{
		status: http.StatusUnsupportedMediaType, Code: "UNSUPPORTED_MEDIA_TYPE",
		Message: "Content-Type must be application/json.",
	}
	errDivisionByZero = &apiError{
		status: http.StatusUnprocessableEntity, Code: "DIVISION_BY_ZERO", Field: "operands[1]",
		Message: "Cannot divide by zero.",
	}
	errNegativeSquareRoot = &apiError{
		status: http.StatusUnprocessableEntity, Code: "NEGATIVE_SQUARE_ROOT", Field: "operands[0]",
		Message: "Cannot take the square root of a negative number.",
	}
	errUndefinedResult = &apiError{
		status: http.StatusUnprocessableEntity, Code: "UNDEFINED_RESULT",
		Message: "A negative base with a fractional exponent is not supported.",
	}
	errResultOutOfRange = &apiError{
		status: http.StatusUnprocessableEntity, Code: "RESULT_OUT_OF_RANGE",
		Message: "The result is too large to be represented.",
	}
	errInternal = &apiError{
		status: http.StatusInternalServerError, Code: "INTERNAL_ERROR",
		Message: "An unexpected error occurred.",
	}
)

func invalidOperandCount(want int) *apiError {
	message := fmt.Sprintf("Exactly %d operands are required.", want)
	if want == 1 {
		message = "Exactly 1 operand is required."
	}
	return &apiError{
		status: http.StatusBadRequest, Code: "INVALID_OPERAND_COUNT", Field: "operands",
		Message: message,
	}
}

func invalidOperand(field string) *apiError {
	return &apiError{
		status: http.StatusBadRequest, Code: "INVALID_OPERAND", Field: field,
		Message: "Operands must be numbers within the supported range.",
	}
}

func fromCalculatorError(err error) *apiError {
	switch {
	case errors.Is(err, calculator.ErrDivisionByZero):
		return errDivisionByZero
	case errors.Is(err, calculator.ErrNegativeSquareRoot):
		return errNegativeSquareRoot
	case errors.Is(err, calculator.ErrUndefinedResult):
		return errUndefinedResult
	case errors.Is(err, calculator.ErrResultOutOfRange):
		return errResultOutOfRange
	case errors.Is(err, calculator.ErrUnknownOperation):
		return errInvalidOperation
	default:
		return errInternal
	}
}
