package runtime

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestGracefulShutdownDrainsInFlight(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	entered, release, draining := make(chan struct{}), make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		<-release
		_, _ = w.Write([]byte("completed"))
	})
	go func() {
		done <- Serve(ctx, listener, handler, 2*time.Second, func() { close(draining) }, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	}()
	response := make(chan string, 1)
	go func() {
		client := http.Client{Timeout: 3 * time.Second}
		res, err := client.Get("http://" + listener.Addr().String())
		if err != nil {
			response <- "failed"
			return
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		response <- string(body)
	}()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("request did not enter")
	}
	cancel()
	select {
	case <-draining:
	case <-time.After(time.Second):
		t.Fatal("drain not signalled")
	}
	select {
	case err := <-done:
		t.Fatalf("returned before request completed: %v", err)
	default:
	}
	close(release)
	if body := <-response; body != "completed" {
		t.Fatal(body)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestShutdownDeadlineIsAnError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	entered := make(chan struct{})
	done := make(chan error, 1)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { close(entered); <-r.Context().Done() })
	go func() {
		done <- Serve(ctx, listener, handler, 20*time.Millisecond, func() {}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	}()
	go func() {
		client := http.Client{Timeout: time.Second}
		res, err := client.Get("http://" + listener.Addr().String())
		if err == nil {
			_ = res.Body.Close()
		}
	}()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("request did not enter")
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("deadline reported success")
		}
	case <-time.After(time.Second):
		t.Fatal("unbounded shutdown")
	}
}
