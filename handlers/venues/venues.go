package venues

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type VenueForm struct {
	Name     string  `json:"name"`
	Capacity *int64  `json:"capacity"`
	Notes    *string `json:"notes"`
}

func (f *VenueForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Capacity, rule.Min(0)),
		rule.Field(&f.Notes, rule.Max(10000)),
	)
}

func Index(r *web.Request) *web.Response {
	venues, err := model.Query[models.Venue]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Venues/Index", inertia.Props{
		"user":   models.CurrentUser(r),
		"venues": venues,
	})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageVenues(&models.Venue{})); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Venues/Create", inertia.Props{"user": models.CurrentUser(r)})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageVenues(&models.Venue{})); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[VenueForm]()
	if err != nil {
		return web.Fail(err)
	}

	venue := models.Venue{
		Name:     form.Name,
		Capacity: form.Capacity,
		Notes:    form.Notes,
	}
	if err := model.Create(r, &venue); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Venue added.")

	return web.RedirectRoute("venues.index")
}

func Destroy(r *web.Request) *web.Response {
	venue, err := model.FromRoute[models.Venue](r, "venue")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageVenues(&venue)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &venue); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Venue removed.")

	return web.RedirectRoute("venues.index")
}
