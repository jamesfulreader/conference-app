package programsessions

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SessionForm struct {
	TrackID  int64     `json:"track_id"`
	VenueID  *int64    `json:"venue_id"`
	Title    string    `json:"title"`
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
}

func (f *SessionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TrackID, rule.Required, model.Exists[models.Track]()),
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.StartsAt, rule.Required),
		rule.Field(&f.EndsAt, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	sessions, err := model.Query[models.ProgramSession]().
		With("track", "venue").
		OrderBy("starts_at").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	venues, err := model.Query[models.Venue]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("ProgramSessions/Index", inertia.Props{
		"user":     models.CurrentUser(r),
		"sessions": sessions,
		"venues":   venues,
	})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageProgramSessions(&models.ProgramSession{})); err != nil {
		return web.Fail(err)
	}

	tracks, err := model.Query[models.Track]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	venues, err := model.Query[models.Venue]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("ProgramSessions/Create", inertia.Props{
		"user":   models.CurrentUser(r),
		"tracks": tracks,
		"venues": venues,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageProgramSessions(&models.ProgramSession{})); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SessionForm]()
	if err != nil {
		return web.Fail(err)
	}

	if !form.EndsAt.After(form.StartsAt) {
		var errs validation.Errors
		errs.Add("ends_at", "End time must be after start time.")
		return web.InvalidErrors(errs)
	}

	session := models.ProgramSession{
		TrackID:  form.TrackID,
		VenueID:  form.VenueID,
		Title:    form.Title,
		StartsAt: form.StartsAt,
		EndsAt:   form.EndsAt,
	}
	if err := model.Create(r, &session); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Session added to the programme.")

	return web.RedirectRoute("programsessions.index")
}

func Destroy(r *web.Request) *web.Response {
	session, err := model.FromRoute[models.ProgramSession](r, "session")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageProgramSessions(&session)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &session); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Session removed from the programme.")

	return web.RedirectRoute("programsessions.index")
}
