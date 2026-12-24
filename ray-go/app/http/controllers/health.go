package controllers

import (
	"context"
	"database/sql"
	"ray/ray-go/app/runtime"
	"sync/atomic"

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
	deadline, cancel := context.WithTimeout(ctx.Context(), runtime.DatabaseProbeTimeout)
	defer cancel()
	if err := runtime.ProbeDatabase(deadline, h.Database); err != nil {
		return ctx.Response().Json(503, http.Json{"status": "unavailable"})
	}
	return ctx.Response().Json(200, http.Json{"status": "ok"})
}
