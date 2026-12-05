package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/lobbies"
	"app/handlers/notifications"
	"app/handlers/updatechecks"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", lobbies.Index)
	route.Post("/notifications", notifications.Store)
	route.Post("/update-checks", updatechecks.Store)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
