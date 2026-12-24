package routes

import (
	http "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/contracts/route"
	"ray/ray-go/app/http/controllers"
)

func Register(router route.Route, health *controllers.Health) {
	// In the pinned Gin provider Recover rebuilds the engine: configure it
	// before registering routes or the live engine loses those registrations.
	router.Recover(func(ctx http.Context, _ any) {
		_ = ctx.Response().Json(500, http.Json{"code": "internal_error"}).Abort()
	})
	router.Get("/health/live", health.Live)
	router.Get("/health/ready", health.Ready)
	router.Fallback(func(ctx http.Context) http.Response { return ctx.Response().Json(404, http.Json{"code": "not_found"}) })
}
