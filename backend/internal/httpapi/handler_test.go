package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const calculatePath = "/api/v1/calculate"

func send(method, path, contentType, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	recorder := httptest.NewRecorder()
	NewRouter().ServeHTTP(recorder, request)
	return recorder
}

func assertJSON(t *testing.T, response *httptest.ResponseRecorder, status int, body string) {
	t.Helper()
	if response.Code != status {
		t.Errorf("status = %d, want %d", response.Code, status)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	if got := strings.TrimSpace(response.Body.String()); got != body {
		t.Errorf("body = %s, want %s", got, body)
	}
}

func assertError(t *testing.T, response *httptest.ResponseRecorder, status int, code, field string) {
	t.Helper()
	if response.Code != status {
		t.Errorf("status = %d, want %d", response.Code, status)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	var body struct {
		Error map[string]string `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if body.Error["code"] != code {
		t.Errorf("code = %q, want %q", body.Error["code"], code)
	}
	if body.Error["message"] == "" {
		t.Error("message is empty")
	}
	gotField, hasField := body.Error["field"]
	if gotField != field {
		t.Errorf("field = %q, want %q", gotField, field)
	}
	if field == "" && hasField {
		t.Error("general errors must omit field")
	}
}

func TestCalculateEndpoint(t *testing.T) {
	tests := []struct {
		name, body, want string
	}{
		{"add", `{"operation":"add","operands":[5,3]}`, `{"result":8}`},
		{"subtract", `{"operation":"subtract","operands":[5,3]}`, `{"result":2}`},
		{"multiply", `{"operation":"multiply","operands":[5,3]}`, `{"result":15}`},
		{"divide", `{"operation":"divide","operands":[10,4]}`, `{"result":2.5}`},
		{"power", `{"operation":"power","operands":[2,10]}`, `{"result":1024}`},
		{"zero to the power of zero", `{"operation":"power","operands":[0,0]}`, `{"result":1}`},
		{"sqrt", `{"operation":"sqrt","operands":[9]}`, `{"result":3}`},
		{"percentage", `{"operation":"percentage","operands":[20,50]}`, `{"result":10}`},
		{"negative decimals", `{"operation":"add","operands":[-1.5,-2]}`, `{"result":-3.5}`},
		{"exponent notation", `{"operation":"add","operands":[1e3,1]}`, `{"result":1001}`},
		{"negative zero", `{"operation":"multiply","operands":[0,-5]}`, `{"result":0}`},
		{"surrounding whitespace", " {\"operation\":\"add\",\"operands\":[5,3]}\n", `{"result":8}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := send(http.MethodPost, calculatePath, "application/json", tt.body)
			assertJSON(t, response, http.StatusOK, tt.want)
		})
	}
}

func TestCalculateEndpointRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name, body  string
		status      int
		code, field string
	}{
		{"empty body", ``, 400, "INVALID_JSON", ""},
		{"malformed JSON", `{"operation":`, 400, "INVALID_JSON", ""},
		{"not an object", `[5,3]`, 400, "INVALID_JSON", ""},
		{"unknown property", `{"operation":"add","operands":[5,3],"x":1}`, 400, "INVALID_JSON", ""},
		{"two JSON values", `{"operation":"add","operands":[5,3]}{}`, 400, "INVALID_JSON", ""},
		{"NaN literal", `{"operation":"add","operands":[NaN,3]}`, 400, "INVALID_JSON", ""},

		{"missing operation", `{"operands":[5,3]}`, 400, "INVALID_OPERATION", "operation"},
		{"null operation", `{"operation":null,"operands":[5,3]}`, 400, "INVALID_OPERATION", "operation"},
		{"numeric operation", `{"operation":1,"operands":[5,3]}`, 400, "INVALID_OPERATION", "operation"},
		{"unknown operation", `{"operation":"modulo","operands":[5,3]}`, 400, "INVALID_OPERATION", "operation"},
		{"uppercase operation", `{"operation":"ADD","operands":[5,3]}`, 400, "INVALID_OPERATION", "operation"},

		{"missing operands", `{"operation":"add"}`, 400, "INVALID_OPERAND_COUNT", "operands"},
		{"null operands", `{"operation":"add","operands":null}`, 400, "INVALID_OPERAND_COUNT", "operands"},
		{"no operands", `{"operation":"add","operands":[]}`, 400, "INVALID_OPERAND_COUNT", "operands"},
		{"one operand", `{"operation":"add","operands":[5]}`, 400, "INVALID_OPERAND_COUNT", "operands"},
		{"three operands", `{"operation":"add","operands":[5,3,1]}`, 400, "INVALID_OPERAND_COUNT", "operands"},

		{"sqrt without operands", `{"operation":"sqrt","operands":[]}`, 400, "INVALID_OPERAND_COUNT", "operands"},
		{"sqrt with two operands", `{"operation":"sqrt","operands":[9,4]}`, 400, "INVALID_OPERAND_COUNT", "operands"},
		{"power with one operand", `{"operation":"power","operands":[2]}`, 400, "INVALID_OPERAND_COUNT", "operands"},

		{"operands not an array", `{"operation":"add","operands":5}`, 400, "INVALID_OPERAND", "operands"},
		{"text in first operand", `{"operation":"add","operands":["5",3]}`, 400, "INVALID_OPERAND", "operands[0]"},
		{"text in second operand", `{"operation":"add","operands":[5,"3"]}`, 400, "INVALID_OPERAND", "operands[1]"},
		{"null operand", `{"operation":"add","operands":[null,5]}`, 400, "INVALID_OPERAND", "operands[0]"},
		{"operand out of range", `{"operation":"add","operands":[5,1e999]}`, 400, "INVALID_OPERAND", "operands[1]"},

		{"body too large", `{"operation":"add","operands":[5,3]}` + strings.Repeat(" ", maxBodyBytes), 413, "BODY_TOO_LARGE", ""},

		{"division by zero", `{"operation":"divide","operands":[5,0]}`, 422, "DIVISION_BY_ZERO", "operands[1]"},
		{"zero divided by zero", `{"operation":"divide","operands":[0,0]}`, 422, "DIVISION_BY_ZERO", "operands[1]"},
		{"negative square root", `{"operation":"sqrt","operands":[-1]}`, 422, "NEGATIVE_SQUARE_ROOT", "operands[0]"},
		{"zero to a negative power", `{"operation":"power","operands":[0,-1]}`, 422, "DIVISION_BY_ZERO", "operands[1]"},
		{"negative base, fractional exponent", `{"operation":"power","operands":[-8,0.5]}`, 422, "UNDEFINED_RESULT", ""},
		{"power overflow", `{"operation":"power","operands":[10,309]}`, 422, "RESULT_OUT_OF_RANGE", ""},
		{"percentage overflow", `{"operation":"percentage","operands":[1e308,1e308]}`, 422, "RESULT_OUT_OF_RANGE", ""},
		{"overflow", `{"operation":"multiply","operands":[1e308,10]}`, 422, "RESULT_OUT_OF_RANGE", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := send(http.MethodPost, calculatePath, "application/json", tt.body)
			assertError(t, response, tt.status, tt.code, tt.field)
		})
	}
}

func TestOperandCountMessageMatchesTheOperation(t *testing.T) {
	tests := []struct{ operation, want string }{
		{"sqrt", "Exactly 1 operand is required."},
		{"power", "Exactly 2 operands are required."},
	}
	for _, tt := range tests {
		t.Run(tt.operation, func(t *testing.T) {
			body := `{"operation":"` + tt.operation + `","operands":[]}`
			response := send(http.MethodPost, calculatePath, "application/json", body)
			if !strings.Contains(response.Body.String(), tt.want) {
				t.Errorf("body = %s, want message %q", response.Body, tt.want)
			}
		})
	}
}

func TestBodySizeLimitIsInclusive(t *testing.T) {
	body := `{"operation":"add","operands":[5,3]}`
	body += strings.Repeat(" ", maxBodyBytes-len(body))
	response := send(http.MethodPost, calculatePath, "application/json", body)
	assertJSON(t, response, http.StatusOK, `{"result":8}`)
}

func TestContentType(t *testing.T) {
	body := `{"operation":"add","operands":[5,3]}`

	t.Run("accepts charset", func(t *testing.T) {
		response := send(http.MethodPost, calculatePath, "application/json; charset=utf-8", body)
		assertJSON(t, response, http.StatusOK, `{"result":8}`)
	})
	for _, contentType := range []string{"", "text/plain", "application/x-www-form-urlencoded"} {
		t.Run("rejects "+contentType, func(t *testing.T) {
			response := send(http.MethodPost, calculatePath, contentType, body)
			assertError(t, response, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "")
		})
	}
}

func TestMethodNotAllowed(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			response := send(method, calculatePath, "", "")
			assertError(t, response, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "")
			if got := response.Header().Get("Allow"); got != http.MethodPost {
				t.Errorf("Allow = %q, want POST", got)
			}
		})
	}
}

func TestUnknownAPIRoute(t *testing.T) {
	response := send(http.MethodGet, "/api/v1/unknown", "", "")
	assertError(t, response, http.StatusNotFound, "NOT_FOUND", "")
}

func TestHealth(t *testing.T) {
	response := send(http.MethodGet, "/healthz", "", "")
	assertJSON(t, response, http.StatusOK, `{"status":"ok"}`)
}

func TestUnexpectedFailuresHideDetails(t *testing.T) {
	t.Run("panic", func(t *testing.T) {
		handler := recoverPanics(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			panic("secret detail")
		}))
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

		assertError(t, recorder, http.StatusInternalServerError, "INTERNAL_ERROR", "")
		if strings.Contains(recorder.Body.String(), "secret") {
			t.Error("response leaks internal details")
		}
	})
	t.Run("unmapped error", func(t *testing.T) {
		if got := fromCalculatorError(errors.New("secret detail")); got != errInternal {
			t.Errorf("got %+v, want errInternal", got)
		}
	})
}
