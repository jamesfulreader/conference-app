package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/camerareadies"
	"app/handlers/dashboard"
	"app/handlers/paperdecisions"
	"app/handlers/paperresubmissions"
	"app/handlers/papers"
	"app/handlers/preferences"
	"app/handlers/program"
	"app/handlers/programsessions"
	"app/handlers/registrations"
	"app/handlers/reports"
	"app/handlers/reviewresponses"
	"app/handlers/reviews"
	"app/handlers/scheduleentries"
	"app/handlers/sessions"
	"app/handlers/venues"
	"app/handlers/welcome"
	"app/handlers/workshops"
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
		route.Get("/dashboard", dashboard.Show).Name("dashboard.author")
		route.Get("/dashboard/author", dashboard.Author).Name("dashboard.author.explicit")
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
		route.Get("/papers/{paper}/decision/create", paperdecisions.Create).Name("paperdecisions.create")
		route.Post("/papers/{paper}/decision", paperdecisions.Store).Name("paperdecisions.store")
		route.Get("/papers/{paper}/resubmissions/create", paperresubmissions.Create).Name("paperresubmissions.create")
		route.Post("/papers/{paper}/resubmissions", paperresubmissions.Store).Name("paperresubmissions.store")
		route.Get("/papers/{paper}/camera-ready/create", camerareadies.Create).Name("camerareadies.create")
		route.Post("/papers/{paper}/camera-ready", camerareadies.Store).Name("camerareadies.store")
		route.Get("/papers/{paper}/reviews/create", reviews.Create).Name("reviews.create")
		route.Post("/papers/{paper}/reviews", reviews.Store).Name("reviews.store")

		route.Get("/reviews", reviews.Index).Name("reviews.index")
		route.Get("/reviews/{review}", reviews.Show).Name("reviews.show")
		route.Patch("/reviews/{review}", reviews.Update).Name("reviews.update")
		route.Post("/reviews/{review}/response", reviewresponses.Store).Name("reviewresponses.store")

		route.Get("/reports", reports.Show).Name("reports.show")

		route.Get("/venues", venues.Index).Name("venues.index")
		route.Get("/venues/create", venues.Create).Name("venues.create")
		route.Post("/venues", venues.Store).Name("venues.store")
		route.Delete("/venues/{venue}", venues.Destroy).Name("venues.destroy")

		route.Get("/program", program.Show).Name("program.show")
		route.Get("/sessions", programsessions.Index).Name("programsessions.index")
		route.Get("/sessions/create", programsessions.Create).Name("programsessions.create")
		route.Post("/sessions", programsessions.Store).Name("programsessions.store")
		route.Delete("/sessions/{session}", programsessions.Destroy).Name("programsessions.destroy")
		route.Get("/sessions/{session}/entries", scheduleentries.Show).Name("scheduleentries.show")
		route.Post("/sessions/{session}/entries", scheduleentries.Store).Name("scheduleentries.store")
		route.Delete("/sessions/{session}/entries/{entry}", scheduleentries.Destroy).Name("scheduleentries.destroy")

		route.Get("/workshops", workshops.Index).Name("workshops.index")
		route.Get("/workshops/create", workshops.Create).Name("workshops.create")
		route.Post("/workshops", workshops.Store).Name("workshops.store")
		route.Post("/workshops/{workshop}/decide", workshops.Decide).Name("workshops.decide")
		route.Post("/workshops/{workshop}/enroll", workshops.Enroll).Name("workshops.enroll")
		route.Delete("/workshops/{workshop}/enroll", workshops.Withdraw).Name("workshops.withdraw")
	})

	route.Get("/", welcome.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
