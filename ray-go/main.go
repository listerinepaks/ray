package main

import (
	"errors"
	"log/slog"
	"net"
	"os"

	"ray/ray-go/app/observability"
	"ray/ray-go/app/runtime"
	"ray/ray-go/bootstrap"
	"ray/ray-go/config"
)

var buildVersion = "dev"
var buildCommit = "unknown"

func main() {
	logger := observability.New(os.Stderr)
	if err := run(logger); err != nil {
		logger.Error("startup_or_runtime_failed", "code", err.Error())
		os.Exit(1)
	}
}

func run(logger *slog.Logger) (result error) {
	defer func() {
		if recover() != nil {
			result = errors.New("unexpected_runtime_failure")
		}
	}()
	if len(os.Args) != 1 {
		return errors.New("arguments_not_supported")
	}
	if err := config.LoadEnvFiles(".env", "config/.env"); err != nil {
		return err
	}
	settings, err := config.Read(os.Getenv)
	if err != nil {
		return err
	}
	app, err := bootstrap.Boot(settings, logger, buildVersion, buildCommit)
	if err != nil {
		return err
	}
	defer func() {
		if err := app.Close(); err != nil {
			result = errors.New("application_close_failed")
		}
	}()
	listener, err := net.Listen("tcp", settings.Address)
	if err != nil {
		return errors.New("listener_unavailable")
	}
	defer listener.Close()
	return runtime.Serve(app.Framework.Context(), listener, app.Handler, settings.ShutdownTimeout,
		func() { app.Health.Accepting.Store(false) }, logger)
}
