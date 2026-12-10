package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	return inertia.Render("Dashboard", inertia.Props{"user": user})
}

func Author(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	return inertia.Render("Dashboard", inertia.Props{"user": user})
}

func Reviewer(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.Reviewer {
		return web.Abort(403)
	}

	return inertia.Render("Dashboard", inertia.Props{"user": user})
}

func Editor(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.Editor && user.Role != models.Chair {
		return web.Abort(403)
	}

	return inertia.Render("Dashboard", inertia.Props{"user": user})
}
