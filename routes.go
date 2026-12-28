package main

import (
	"net/http"

	velocity "go.vel.build/velocity"
	"go.vel.build/velocity/web"
)

// routes adds the routes to app.Web. A path no route has, and an error a
// handler returns, get a JSON answer from the router.
func routes(app *velocity.App) error {
	// A load balancer asks here.
	app.Web.Handle("GET /health", health)

	// The API's own routes start with /api. app.DB, app.Cache and app.Files
	// are ready for their handlers.
	api := app.Web.Group("/api")
	api.Handle("GET /health", health)

	return nil
}

// health says that the app answers. It checks no database and no cache: a
// slow one would take every copy of the app out of service at once.
func health(w http.ResponseWriter, _ *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")

	return web.JSON(w, map[string]string{"status": "ok"})
}
