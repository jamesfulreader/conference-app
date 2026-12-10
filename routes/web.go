package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create)
		route.Post("/register", registrations.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)
		route.Get("/dashboard", dashboard.Author).Name("dashboard.author")
		route.Get("/dashboard/editor", dashboard.Editor).Name("dashboard.editor")
		route.Get("/dashboard/reviewer", dashboard.Reviewer).Name("dashboard.reviewer")
	})

	route.Get("/", welcome.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
