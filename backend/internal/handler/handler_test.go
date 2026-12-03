package handler

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func do(h http.Handler, method, path, body, contentType string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCalculate(t *testing.T) {
	const js = "application/json"
	tests := []struct {
		name, body, contentType string
		status                  int
		wantBody                string
	}{
		{"addition", `{"expression":"10+5"}`, js, 200, `"result":15`},
		{"BODMAS precedence", `{"expression":"2+3*4"}`, js, 200, `"result":14`},
		{"brackets", `{"expression":"(2+3)*4"}`, js, 200, `"result":20`},
		{"sqrt and power", `{"expression":"sqrt(16)+2^3"}`, js, 200, `"result":12`},
		{"percentage", `{"expression":"20%*200"}`, js, 200, `"result":40`},
		{"float noise is rounded away", `{"expression":"0.1+0.2"}`, js, 200, `"result":0.3}`},
		{"negative zero serialises as 0", `{"expression":"-1*0"}`, js, 200, `"result":0}`},
		{"charset parameter accepted", `{"expression":"1+1"}`, "application/json; charset=utf-8", 200, `"result":2`},

		{"syntax error", `{"expression":"2+"}`, js, 400, `"error":"invalid_expression"`},
		{"empty expression", `{"expression":""}`, js, 400, `"error":"invalid_expression"`},
		{"leading percentage", `{"expression":"%50"}`, js, 400, `"error":"invalid_percentage_expression"`},
		{"percentage missing operator", `{"expression":"20%200"}`, js, 400, `"error":"invalid_percentage_expression"`},
		{"missing expression field", `{}`, js, 400, `"error":"invalid_expression"`},
		{"division by zero", `{"expression":"1/0"}`, js, 422, `"error":"invalid_calculation"`},
		{"negative square root", `{"expression":"sqrt(-1)"}`, js, 422, `"error":"invalid_calculation"`},
		{"non-real power", `{"expression":"(-2)^0.5"}`, js, 422, `"error":"invalid_calculation"`},
		{"overflow", `{"expression":"10^1000"}`, js, 422, `"error":"result_out_of_range"`},

		{"unknown field", `{"expression":"1+1","extra":true}`, js, 400, `"error":"invalid_json"`},
		{"malformed JSON", `{"expression":`, js, 400, `"error":"invalid_json"`},
		{"empty body", ``, js, 400, `"error":"invalid_json"`},
		{"expression is not a string", `{"expression":42}`, js, 400, `"error":"invalid_json"`},

		{"missing content type", `{"expression":"1+1"}`, "", 415, `"error":"unsupported_media_type"`},
		{"text/plain content type", `{"expression":"1+1"}`, "text/plain", 415, `"error":"unsupported_media_type"`},
		{"unparseable content type", `{"expression":"1+1"}`, "///", 415, `"error":"unsupported_media_type"`},
	}

	h := New(discardLogger())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(h, http.MethodPost, "/api/v1/calculate", tt.body, tt.contentType)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.status, rec.Body)
			}
			if !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Fatalf("body %q does not contain %q", rec.Body, tt.wantBody)
			}
			if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
		})
	}
}

func TestRequestBodyLimit(t *testing.T) {
	h := New(discardLogger())
	tests := map[string]string{
		"oversized field": `{"expression":"1+1","padding":"` + strings.Repeat("x", maxRequestBodyBytes) + `"}`,
		"trailing whitespace pushes a valid body over the limit": `{"expression":"1+1"}` + strings.Repeat(" ", maxRequestBodyBytes+1),
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			rec := do(h, http.MethodPost, "/api/v1/calculate", body, "application/json")
			if rec.Code != http.StatusRequestEntityTooLarge || !strings.Contains(rec.Body.String(), `"error":"request_too_large"`) {
				t.Fatalf("status=%d body=%s; want 413 request_too_large", rec.Code, rec.Body)
			}
		})
	}
}

func TestRoutingStatusCodes(t *testing.T) {
	h := New(discardLogger())
	tests := []struct {
		name, method, path string
		status             int
		allow              string
	}{
		{"unknown path", http.MethodGet, "/nope", http.StatusNotFound, ""},
		{"unknown api path", http.MethodGet, "/api/v1/nope", http.StatusNotFound, ""},
		{"wrong method on calculate", http.MethodGet, "/api/v1/calculate", http.StatusMethodNotAllowed, "POST"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(h, tt.method, tt.path, "", "")
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.status, rec.Body)
			}
			if got := rec.Header().Get("Allow"); got != tt.allow {
				t.Errorf("Allow = %q, want %q", got, tt.allow)
			}
		})
	}
}

func TestNilLoggerFallsBackToDefault(t *testing.T) {
	rec := do(New(nil), http.MethodPost, "/api/v1/calculate", `{"expression":"1+1"}`, "application/json")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestClassifyUnknownErrorIs500(t *testing.T) {
	if status, code := classify(errors.New("surprise")); status != http.StatusInternalServerError || code != "internal_error" {
		t.Fatalf("classify = %d %s", status, code)
	}
}

func TestUnexpectedEvaluatorErrorIsHiddenFrom500Response(t *testing.T) {
	a := &api{
		logger:   discardLogger(),
		evaluate: func(string) (float64, error) { return 0, errors.New("secret internal detail") },
	}
	rec := do(http.HandlerFunc(a.calculate), http.MethodPost, "/api/v1/calculate", `{"expression":"1+1"}`, "application/json")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret") || !strings.Contains(rec.Body.String(), `"error":"internal_error"`) {
		t.Fatalf("body leaks internals or has wrong code: %s", rec.Body)
	}
}

type failingWriter struct{ http.ResponseWriter }

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("client went away") }

func TestEncodeFailureIsLogged(t *testing.T) {
	var buf bytes.Buffer
	a := &api{logger: slog.New(slog.NewJSONHandler(&buf, nil))}
	a.writeJSON(failingWriter{httptest.NewRecorder()}, http.StatusOK, map[string]string{"a": "b"})
	if !strings.Contains(buf.String(), "failed to encode response") {
		t.Fatalf("expected encode failure to be logged, got %q", buf.String())
	}
}
