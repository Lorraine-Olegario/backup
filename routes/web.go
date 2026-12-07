package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/backups"
	"app/handlers/backupsources"
	"app/handlers/driveaccount"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", backups.Index)
	route.Post("/backups", backups.Store)

	route.Post("/sources", backupsources.Store)
	route.Delete("/sources/{source}", backupsources.Destroy)

	route.Get("/auth/google/redirect", driveaccount.Redirect)
	route.Get("/auth/google/callback", driveaccount.Callback)
	route.Delete("/drive-account", driveaccount.Destroy)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
