package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/papers"
	"app/handlers/preferences"
	"app/handlers/registrations"
	"app/handlers/reviewresponses"
	"app/handlers/reviews"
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

		route.Get("/preferences", preferences.Edit).Name("preferences.edit")
		route.Put("/preferences", preferences.Update).Name("preferences.update")

		route.Get("/papers", papers.Index).Name("papers.index")
		route.Get("/papers/create", papers.Create).Name("papers.create")
		route.Post("/papers", papers.Store).Name("papers.store")
		route.Get("/papers/{paper}", papers.Show).Name("papers.show")
		route.Delete("/papers/{paper}", papers.Destroy).Name("papers.destroy")
		route.Get("/papers/{paper}/file", papers.File).Name("papers.file")
		route.Get("/papers/{paper}/reviews/create", reviews.Create).Name("reviews.create")
		route.Post("/papers/{paper}/reviews", reviews.Store).Name("reviews.store")

		route.Get("/reviews", reviews.Index).Name("reviews.index")
		route.Get("/reviews/{review}", reviews.Show).Name("reviews.show")
		route.Patch("/reviews/{review}", reviews.Update).Name("reviews.update")
		route.Post("/reviews/{review}/response", reviewresponses.Store).Name("reviewresponses.store")
	})

	route.Get("/", welcome.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
