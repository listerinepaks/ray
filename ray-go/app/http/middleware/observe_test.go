package middleware

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestLoggingExcludesCredentialsAndPanicValues(t *testing.T) {
	var logs bytes.Buffer
	handler := Observe(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("secret-sentinel") }), slog.New(slog.NewJSONHandler(&logs, nil)))
	request := httptest.NewRequest("GET", "http://localhost/secret-sentinel?token=secret-sentinel", strings.NewReader("secret-sentinel"))
	request.Header.Set("Authorization", "Token secret-sentinel")
	request.Header.Set("Cookie", "session=secret-sentinel")
	request.Header.Set("X-Request-ID", "secret-sentinel")
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, request)
	if result.Code != 500 || strings.Contains(logs.String()+result.Body.String()+result.Header().Get("X-Request-ID"), "secret-sentinel") {
		t.Fatal("credential/panic leaked")
	}
	if len(result.Header().Get("X-Request-ID")) != 32 || !strings.Contains(logs.String(), `"operation":"unmatched"`) {
		t.Fatal("missing request metadata")
	}
}

func TestCancelledRequestIsNotLoggedAsSuccessful(t *testing.T) {
	var logs bytes.Buffer
	handler := Observe(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}), slog.New(slog.NewJSONHandler(&logs, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, httptest.NewRequest("GET", "/health/ready", nil).WithContext(ctx))
	if !strings.Contains(logs.String(), `"status":0`) || !strings.Contains(logs.String(), `"cancelled":true`) {
		t.Fatal(logs.String())
	}
}
