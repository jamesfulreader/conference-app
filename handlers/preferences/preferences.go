package preferences

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateTracks struct {
	TrackIDs []int64 `json:"track_ids"`
}

func (f *UpdateTracks) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TrackIDs,
			rule.Required,
			rule.Min(1),
			rule.Max(3),
			rule.Each(model.Exists[models.Track](), rule.Distinct),
		),
	)
}

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.Reviewer {
		return web.Abort(403)
	}

	tracks, err := model.Query[models.Track]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	mine, err := model.Query[models.ReviewerTrack]().WhereEq("user_id", user.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	trackIDs := make([]int64, 0, len(mine))
	for _, link := range mine {
		trackIDs = append(trackIDs, link.TrackID)
	}

	return inertia.Render("Preferences/Edit", inertia.Props{
		"user":      user,
		"tracks":    tracks,
		"track_ids": trackIDs,
	})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.Reviewer {
		return web.Abort(403)
	}

	form, err := r.Validate[UpdateTracks]()
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.ReviewerTrack]().WhereEq("user_id", user.ID).Delete(ctx); err != nil {
			return err
		}

		for _, trackID := range form.TrackIDs {
			link := models.ReviewerTrack{UserID: user.ID, TrackID: trackID}
			if err := model.Create(ctx, &link); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Preferred tracks saved.")

	return web.RedirectRoute("preferences.edit")
}
