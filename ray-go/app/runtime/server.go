package runtime

import (
	"context"
	"errors"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// Serve owns net/http timeouts and shutdown, serving the Goravel route handler.
// Callers close database resources only after this function finishes draining.
func Serve(ctx context.Context, listener net.Listener, handler http.Handler, timeout time.Duration, draining func(), logger *slog.Logger) error {
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second,
		WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10, ErrorLog: log.New(io.Discard, "", 0)}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	logger.Info("server_started", "address", listener.Addr().String())
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			return errors.New("http_serve_failed")
		}
		return nil
	case <-ctx.Done():
		draining()
		logger.Info("server_draining")
		deadline, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		if err := server.Shutdown(deadline); err != nil {
			_ = server.Close()
			<-done
			return errors.New("http_drain_timeout")
		}
		err := <-done
		if !errors.Is(err, http.ErrServerClosed) {
			return errors.New("http_serve_failed")
		}
		logger.Info("server_stopped")
		return nil
	}
}
