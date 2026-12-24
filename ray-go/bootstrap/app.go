package bootstrap

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"

	contracts "github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/contracts/foundation/configuration"
	"github.com/goravel/framework/foundation"
	"github.com/goravel/framework/support"
	"ray/ray-go/app/http/controllers"
	"ray/ray-go/app/http/middleware"
	"ray/ray-go/app/runtime"
	"ray/ray-go/config"
	"ray/ray-go/routes"
)

type Application struct {
	Framework contracts.Application
	Health    *controllers.Health
	Handler   http.Handler
}

func Boot(settings config.Settings, logger *slog.Logger, version, commit string) (*Application, error) {
	working, err := os.Getwd()
	if err != nil {
		return nil, errors.New("working_directory_unavailable")
	}
	dsn, err := runtime.DatabaseDSN(settings.Database, working)
	if err != nil {
		return nil, err
	}
	// Typed preflight owns dotenv parsing/key validation. Prevent a second parser
	// with different error/exit behavior from reading any environment file.
	support.EnvFilePath = ""
	health := &controllers.Health{Version: version, Commit: commit}
	framework := foundation.Setup().WithProviders(Providers).WithConfig(func() {
		config.Configure(foundation.App.MakeConfig(), settings, dsn, logger)
	}).WithMiddleware(func(stack configuration.Middleware) {
		// Health-only scaffold: no session/CORS/TLS/maintenance or asynchronous
		// timeout middleware. net/http and readiness own bounded deadlines.
		stack.Use()
	}).WithCommandsFilter(func() []string { return []string{} }).WithRouting(func() {
		routes.Register(foundation.App.MakeRoute(), health)
	}).Create()
	var db *sql.DB
	if dsn != "" {
		orm := framework.MakeOrm()
		if orm == nil {
			_ = framework.Shutdown()
			return nil, errors.New("database_unavailable")
		}
		db, err = orm.DB()
		if err != nil || db == nil {
			_ = framework.Shutdown()
			return nil, errors.New("database_unavailable")
		}
		ctx, cancel := context.WithTimeout(context.Background(), runtime.DatabaseProbeTimeout)
		err = runtime.ProbeDatabase(ctx, db)
		cancel()
		if err != nil {
			_ = db.Close()
			_ = framework.Shutdown()
			return nil, errors.New("database_unavailable")
		}
	}
	health.Database = db
	health.Accepting.Store(true)
	return &Application{Framework: framework, Health: health, Handler: middleware.Observe(framework.MakeRoute(), logger)}, nil
}

func (app *Application) Close() error {
	app.Health.Accepting.Store(false)
	var err error
	if app.Health.Database != nil {
		err = app.Health.Database.Close()
	}
	return errors.Join(err, app.Framework.Shutdown())
}
