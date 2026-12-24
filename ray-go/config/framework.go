package config

import (
	"log/slog"
	"net/url"

	contracts "github.com/goravel/framework/contracts/config"
	"github.com/goravel/framework/contracts/database/driver"
	"github.com/goravel/framework/contracts/route"
	gin "github.com/goravel/gin/facades"
	sqlite "github.com/goravel/sqlite/facades"
	"ray/ray-go/app/observability"
	"ray/ray-go/app/runtime"
)

func Configure(c contracts.Config, settings Settings, dsn string, logger *slog.Logger) {
	c.Add("app", map[string]any{"name": "Ray", "env": settings.Environment, "debug": false, "timezone": "UTC",
		"locale": "en", "fallback_locale": "en", "key": settings.Key, "disabled_runners": []string{"*"}})
	c.Add("logging", map[string]any{"default": "safe", "channels": map[string]any{
		"safe": map[string]any{"driver": "custom", "via": observability.FrameworkChannel{Logger: logger}},
	}})
	c.Add("http", map[string]any{"default": "gin", "host": "127.0.0.1", "port": "8092",
		"request_timeout": 3, "drivers": map[string]any{"gin": map[string]any{
			"body_limit": 64, "header_limit": 16, "route": func() (route.Route, error) { return gin.Route("gin"), nil },
		}}})
	connection := ""
	database := ""
	if dsn != "" {
		connection = "sqlite"
		// The guarded DSN is constructed by DatabaseDSN. Keep the canonical
		// filename separate from its connection options for schema tooling.
		uri, _ := url.Parse(dsn)
		database = uri.Path
	}
	c.Add("database", map[string]any{"default": connection, "connections": map[string]any{
		"sqlite": map[string]any{"driver": "sqlite", "database": database, "dsn": dsn,
			"via": func() (driver.Driver, error) { return sqlite.Sqlite("sqlite") }},
	}, "pool": map[string]any{"max_idle_conns": runtime.SQLiteMaxIdleConnections, "max_open_conns": runtime.SQLiteMaxOpenConnections, "conn_max_idletime": 0, "conn_max_lifetime": 0},
		"prepare_stmt": map[string]any{"enabled": false}, "migrations": map[string]any{"table": "goravel_migrations"}})
}
