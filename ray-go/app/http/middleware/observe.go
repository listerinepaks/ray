package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"
)

type response struct {
	http.ResponseWriter
	status int
}

func (r *response) Unwrap() http.ResponseWriter { return r.ResponseWriter }
func (r *response) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
		r.ResponseWriter.WriteHeader(status)
	}
}
func (r *response) Write(p []byte) (int, error) {
	if r.status == 0 {
		r.WriteHeader(200)
	}
	return r.ResponseWriter.Write(p)
}

func Observe(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		var random [16]byte
		_, _ = rand.Read(random[:])
		id := hex.EncodeToString(random[:])
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("Cache-Control", "no-store")
		wrapped := &response{ResponseWriter: w}
		defer func() {
			if recover() != nil {
				if wrapped.status == 0 {
					wrapped.Header().Set("Content-Type", "application/json")
					wrapped.WriteHeader(500)
					_, _ = wrapped.Write([]byte("{\"code\":\"internal_error\"}\n"))
				}
			}
			status := wrapped.status
			if status == 0 && r.Context().Err() == nil {
				status = 200
			}
			operation := "unmatched"
			if r.URL.Path == "/health/live" {
				operation = "health.live"
			}
			if r.URL.Path == "/health/ready" {
				operation = "health.ready"
			}
			method := "OTHER"
			if r.Method == "GET" || r.Method == "HEAD" || r.Method == "POST" {
				method = r.Method
			}
			logger.Info("http_request", "request_id", id, "operation", operation, "method", method, "status", status, "cancelled", r.Context().Err() != nil, "duration_ms", time.Since(start).Milliseconds())
		}()
		next.ServeHTTP(wrapped, r)
	})
}
