// This package implements the HTTP API for the calculator application.
// It defines the request and response formats, handles routing, and manages error responses.
package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"calculator/backend/internal/calculator"
)

const maxRequestBodyBytes = 1024

type calculateRequest struct {
	Expression string `json:"expression"`
}

type calculateResponse struct {
	Result float64 `json:"result"`
}

type errorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

type api struct {
	logger   *slog.Logger
	evaluate func(string) (float64, error) // replaceable in tests
}

// New returns the application's HTTP handler.
func New(logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	a := &api{logger: logger, evaluate: calculator.Evaluate}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/calculate", a.calculate)
	return mux
}

// calculate handles POST /api/v1/calculate requests. It reads a JSON body containing a mathematical expression, evaluates it, and returns the result or an error in JSON format.
func (a *api) calculate(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		a.writeError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var req calculateRequest
	if err := decoder.Decode(&req); err != nil {
		a.writeDecodeError(w, err)
		return
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			a.writeError(w, http.StatusBadRequest, "invalid_json", `Request body must be a single JSON object such as {"expression":"2+3*4"}`)
			return
		}
		a.writeDecodeError(w, err)
		return
	}

	result, err := a.evaluate(req.Expression)
	if err != nil {
		status, code := classify(err)
		message := err.Error()
		if status == http.StatusInternalServerError {
			a.logger.Error("unexpected calculator error", "error", err)
			message = "Internal server error"
		}
		a.writeError(w, status, code, message)
		return
	}
	a.writeJSON(w, http.StatusOK, calculateResponse{Result: result})
}

// writeDecodeError handles errors that occur during JSON decoding, such as malformed JSON or request bodies that exceed the size limit. It sends an appropriate HTTP error response.
func (a *api) writeDecodeError(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		a.writeError(w, http.StatusRequestEntityTooLarge, "request_too_large", "Request body exceeds the 1 KB limit")
		return
	}
	a.writeError(w, http.StatusBadRequest, "invalid_json", `Request body must be a single JSON object such as {"expression":"2+3*4"}`)
}

// classify maps a calculator error to an HTTP status and a stable error code.
func classify(err error) (status int, code string) {
	switch {
	case errors.Is(err, calculator.ErrSyntaxPercentage):
		return http.StatusBadRequest, "invalid_percentage_expression"
	case errors.Is(err, calculator.ErrSyntax):
		return http.StatusBadRequest, "invalid_expression"
	case errors.Is(err, calculator.ErrDivisionByZero),
		errors.Is(err, calculator.ErrNegativeSqrt),
		errors.Is(err, calculator.ErrNonRealResult):
		return http.StatusUnprocessableEntity, "invalid_calculation"
	case errors.Is(err, calculator.ErrResultOverflow):
		return http.StatusUnprocessableEntity, "result_out_of_range"
	default:
		return http.StatusInternalServerError, "internal_error"
	}
}

// writeError writes a JSON error response with the given HTTP status, error code, and message.
func (a *api) writeError(w http.ResponseWriter, status int, code, message string) {
	a.writeJSON(w, status, errorResponse{Error: code, Message: message})
}

// writeJSON writes a JSON response with the given HTTP status and value.
func (a *api) writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		a.logger.Error("failed to encode response", "error", err)
	}
}
