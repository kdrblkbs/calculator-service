package api

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(t *testing.T, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	NewHandler(slog.New(slog.NewTextHandler(io.Discard, nil))).ServeHTTP(rec, req)
	return rec
}

// REQ-008
func TestCalculateSuccess(t *testing.T) {
	rec := serve(t, http.MethodPost, "/api/v1/calculate", `{"operation":"multiply","a":6,"b":7}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var resp CalculateResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.Result != 42 {
		t.Errorf("result = %v, want 42", resp.Result)
	}
}

// REQ-005, REQ-006, REQ-008, REQ-011
func TestCalculateErrors(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
	}{
		{"REQ-008 malformed JSON", `{"operation":`, http.StatusBadRequest},
		{"REQ-008 unknown field", `{"operation":"add","a":1,"b":2,"c":3}`, http.StatusBadRequest},
		{"REQ-008 missing operand", `{"operation":"add","a":1}`, http.StatusBadRequest},
		{"REQ-005 division by zero", `{"operation":"divide","a":1,"b":0}`, http.StatusUnprocessableEntity},
		{"REQ-006 unknown operation", `{"operation":"pow","a":1,"b":2}`, http.StatusUnprocessableEntity},
		{"REQ-011 body too large", `{"operation":"add","a":1,"b":2,"pad":"` + strings.Repeat("x", 2048) + `"}`, http.StatusRequestEntityTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, http.MethodPost, "/api/v1/calculate", tt.body)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.status, rec.Body)
			}
			var resp ErrorResponse
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil || resp.Error == "" {
				t.Errorf("expected JSON error body, got %q (%v)", rec.Body, err)
			}
		})
	}
}

// REQ-008
func TestCalculateMethodNotAllowed(t *testing.T) {
	rec := serve(t, http.MethodGet, "/api/v1/calculate", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

// REQ-009
func TestHealthz(t *testing.T) {
	rec := serve(t, http.MethodGet, "/healthz", "")
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

// REQ-010
func TestRequestLogging(t *testing.T) {
	var buf bytes.Buffer
	handler := NewHandler(slog.New(slog.NewJSONHandler(&buf, nil)))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/healthz", nil))

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("log output is not JSON: %v (%q)", err, buf.String())
	}
	if entry["path"] != "/healthz" || entry["status"] != float64(200) || entry["method"] != "GET" {
		t.Errorf("unexpected log entry: %v", entry)
	}
}
