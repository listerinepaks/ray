package controllers_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ray/ray-go/app/observability"
	"ray/ray-go/app/runtime"
	"ray/ray-go/bootstrap"
	"ray/ray-go/config"
	"ray/ray-go/internal/testfixtures"
)

func TestHealthReadiness(t *testing.T) {
	t.Setenv("APP_KEY", strings.Repeat("k", 32))
	fixture := testfixtures.New(t)
	path := fixture.Copy(t)
	var logs bytes.Buffer
	app, err := bootstrap.Boot(config.Settings{Environment: "testing", Key: strings.Repeat("k", 32), Database: path}, observability.New(&logs), "test", "test")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	request := func(t *testing.T, ctx context.Context, path string, status int) {
		t.Helper()
		result := httptest.NewRecorder()
		app.Handler.ServeHTTP(result, httptest.NewRequest("GET", path+"?token=secret-sentinel", nil).WithContext(ctx))
		if result.Code != status || result.Header().Get("Set-Cookie") != "" {
			t.Fatalf("%s: %d %s", path, result.Code, result.Body.String())
		}
		if status == 503 && strings.TrimSpace(result.Body.String()) != `{"status":"unavailable"}` {
			t.Fatal("readiness details exposed")
		}
	}
	request(t, context.Background(), "/health/ready", 200)
	t.Run("saturated pool respects readiness budget and liveness stays live", func(t *testing.T) {
		conn, err := app.Health.Database.Conn(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		waits := app.Health.Database.Stats().WaitCount
		result := httptest.NewRecorder()
		done := make(chan struct{})
		start := time.Now()
		go func() { app.Handler.ServeHTTP(result, httptest.NewRequest("GET", "/health/ready", nil)); close(done) }()
		deadline := time.Now().Add(time.Second)
		for app.Health.Database.Stats().WaitCount == waits && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		if app.Health.Database.Stats().WaitCount == waits {
			t.Fatal("probe did not wait for saturated pool")
		}
		request(t, context.Background(), "/health/live", 200)
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("unbounded readiness")
		}
		if result.Code != 503 || time.Since(start) < runtime.DatabaseProbeTimeout {
			t.Fatalf("deadline/status: %s %d", time.Since(start), result.Code)
		}
		t.Logf("pool_wait_readiness_ms=%d", time.Since(start).Milliseconds())
	})
	request(t, context.Background(), "/health/ready", 200)
	t.Run("database exclusive lock fails safely then recovers", func(t *testing.T) {
		dsn, err := runtime.DatabaseDSN(path, ".")
		if err != nil {
			t.Fatal(err)
		}
		other, err := sql.Open("sqlite3", dsn)
		if err != nil {
			t.Fatal(err)
		}
		defer other.Close()
		tx, err := other.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelLinearizable})
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		start := time.Now()
		request(t, context.Background(), "/health/ready", 503)
		if time.Since(start) > 5*time.Second {
			t.Fatal("lock probe unbounded")
		}
		request(t, context.Background(), "/health/live", 200)
		t.Logf("exclusive_lock_readiness_ms=%d", time.Since(start).Milliseconds())
		if err := tx.Rollback(); err != nil {
			t.Fatal(err)
		}
		request(t, context.Background(), "/health/ready", 200)
	})
	t.Run("request cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if err := runtime.ProbeDatabase(ctx, app.Health.Database); !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled database probe: %v", err)
		}
		result := httptest.NewRecorder()
		app.Handler.ServeHTTP(result, httptest.NewRequest("GET", "/health/ready", nil).WithContext(ctx))
		// Goravel suppresses rendering after the caller context is cancelled;
		// a disconnected caller has no meaningful HTTP status to assert.
		if result.Body.Len() != 0 {
			t.Fatal("response rendered for cancelled caller")
		}
	})
	t.Run("draining", func(t *testing.T) {
		app.Health.Accepting.Store(false)
		defer app.Health.Accepting.Store(true)
		request(t, context.Background(), "/health/ready", 503)
		request(t, context.Background(), "/health/live", 200)
	})
	if err := app.Health.Database.Close(); err != nil {
		t.Fatal(err)
	}
	request(t, context.Background(), "/health/ready", 503)
	request(t, context.Background(), "/health/live", 200)
	if strings.Contains(logs.String(), path) || strings.Contains(logs.String(), "secret-sentinel") {
		t.Fatal("health failure log leaked input")
	}
}
