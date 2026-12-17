package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"github.com/ulisesmonge/MGCalc/backend/internal/calculator"
)

const maxBodyBytes = 1024

type calculation struct {
	operation calculator.Operation
	operands  []float64
}

type calculateResponse struct {
	Result float64 `json:"result"`
}

type errorResponse struct {
	Error *apiError `json:"error"`
}

func handleCalculate(w http.ResponseWriter, r *http.Request) {
	calc, apiErr := readCalculation(w, r)
	if apiErr != nil {
		writeError(w, apiErr)
		return
	}

	result, err := calculator.Calculate(calc.operation, calc.operands...)
	if err != nil {
		writeError(w, fromCalculatorError(err))
		return
	}
	writeJSON(w, http.StatusOK, calculateResponse{Result: result})
}

func readCalculation(w http.ResponseWriter, r *http.Request) (calculation, *apiError) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return calculation{}, errUnsupportedMediaType
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return calculation{}, errBodyTooLarge
		}
		return calculation{}, errInvalidJSON
	}
	return parseCalculation(body)
}

// parseCalculation decodes in stages so that each error names the field at fault.
func parseCalculation(body []byte) (calculation, *apiError) {
	var request struct {
		Operation json.RawMessage `json:"operation"`
		Operands  json.RawMessage `json:"operands"`
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return calculation{}, errInvalidJSON
	}
	if _, err := decoder.Token(); err != io.EOF {
		return calculation{}, errInvalidJSON
	}

	var calc calculation
	if err := json.Unmarshal(request.Operation, &calc.operation); err != nil || !calc.operation.Valid() {
		return calculation{}, errInvalidOperation
	}

	operandCount := calc.operation.OperandCount()
	if isMissing(request.Operands) {
		return calculation{}, invalidOperandCount(operandCount)
	}
	var operands []json.RawMessage
	if err := json.Unmarshal(request.Operands, &operands); err != nil {
		return calculation{}, invalidOperand("operands")
	}
	if len(operands) != operandCount {
		return calculation{}, invalidOperandCount(operandCount)
	}
	calc.operands = make([]float64, operandCount)
	for i, operand := range operands {
		// Unmarshalling null into a float64 succeeds and leaves it at zero.
		if isMissing(operand) || json.Unmarshal(operand, &calc.operands[i]) != nil {
			return calculation{}, invalidOperand(fmt.Sprintf("operands[%d]", i))
		}
	}
	return calc, nil
}

func isMissing(value json.RawMessage) bool {
	return len(value) == 0 || string(value) == "null"
}

func writeError(w http.ResponseWriter, apiErr *apiError) {
	writeJSON(w, apiErr.status, errorResponse{Error: apiErr})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("write response", "error", err)
	}
}
