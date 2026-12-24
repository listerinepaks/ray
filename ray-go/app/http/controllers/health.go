package controllers

import (
	"context"
	"database/sql"
	"sync/atomic"
	"time"

	http "github.com/goravel/framework/contracts/http"
)

type Health struct {
	Database  *sql.DB
	Accepting atomic.Bool
	Version   string
	Commit    string
}

func (h *Health) Live(ctx http.Context) http.Response {
	return ctx.Response().Json(200, http.Json{"status": "ok", "version": h.Version, "commit": h.Commit})
}

func (h *Health) Ready(ctx http.Context) http.Response {
	if !h.Accepting.Load() || h.Database == nil {
		return ctx.Response().Json(503, http.Json{"status": "unavailable"})
	}
	deadline, cancel := context.WithTimeout(ctx.Context(), 2*time.Second)
	defer cancel()
	if err := h.Database.PingContext(deadline); err != nil {
		return ctx.Response().Json(503, http.Json{"status": "unavailable"})
	}
	return ctx.Response().Json(200, http.Json{"status": "ok"})
}
