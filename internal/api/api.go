// Package api exposes the calculator over HTTP.
package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/kdrblkbs/calculator-service/internal/calc"
)

// maxBodyBytes limits request bodies (REQ-011).
const maxBodyBytes = 1 << 10

// CalculateRequest is the body of POST /api/v1/calculate.
type CalculateRequest struct {
	Operation calc.Operation `json:"operation"`
	A         *float64       `json:"a"`
	B         *float64       `json:"b"`
}

// CalculateResponse is returned on success.
type CalculateResponse struct {
	Result float64 `json:"result"`
}

// ErrorResponse is returned on failure.
type ErrorResponse struct {
	Error string `json:"error"`
}

// NewHandler returns the HTTP handler of the service.
func NewHandler(logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/calculate", calculate)
	mux.HandleFunc("GET /healthz", healthz)
	return logRequests(logger, mux)
}

func calculate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req CalculateRequest
	if err := dec.Decode(&req); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeJSON(w, http.StatusRequestEntityTooLarge, ErrorResponse{"request body too large"})
			return
		}
		writeJSON(w, http.StatusBadRequest, ErrorResponse{"invalid JSON request body"})
		return
	}
	if req.A == nil || req.B == nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{"operands a and b are required"})
		return
	}

	result, err := calc.Evaluate(req.Operation, *req.A, *req.B)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, ErrorResponse{err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, CalculateResponse{result})
}

// healthz reports liveness for monitoring (REQ-009).
func healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// logRequests writes one structured log line per request (REQ-010).
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}
