package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Show redirects to the role-specific dashboard so the nav's "Dashboard"
// link always lands the user somewhere useful.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	switch user.Role {
	case models.Editor, models.Chair:
		return web.RedirectRoute("dashboard.editor")
	case models.Reviewer:
		return web.RedirectRoute("dashboard.reviewer")
	default:
		return render(r, user)
	}
}

func Author(r *web.Request) *web.Response {
	return render(r, models.CurrentUser(r))
}

func Reviewer(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.Reviewer {
		return web.Abort(403)
	}
	return render(r, user)
}

func Editor(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.Editor && user.Role != models.Chair {
		return web.Abort(403)
	}
	return render(r, user)
}

func render(r *web.Request, user *models.User) *web.Response {
	stats, err := buildStats(r, user)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Dashboard", inertia.Props{
		"user":  user,
		"stats": stats,
	})
}

func buildStats(r *web.Request, user *models.User) (map[string]int64, error) {
	stats := map[string]int64{
		"papers":            0,
		"reviews_due":       0,
		"pending_decisions": 0,
		"accepted_papers":   0,
		"active_workshops":  0,
		"unread_proposals":  0,
	}

	switch user.Role {
	case models.Author:
		papers, err := model.Query[models.Paper]().WhereEq("submitted_by", user.ID).Count(r)
		if err != nil {
			return nil, err
		}
		stats["papers"] = int64(papers)

		accepted, err := model.Query[models.Paper]().
			WhereEq("submitted_by", user.ID).
			WhereEq("status", models.StatusAccepted).
			Count(r)
		if err != nil {
			return nil, err
		}
		stats["accepted_papers"] = int64(accepted)

	case models.Reviewer:
		reviews, err := model.Query[models.Review]().WhereEq("reviewer_id", user.ID).Get(r)
		if err != nil {
			return nil, err
		}
		stats["papers"] = int64(len(reviews))
		for _, rev := range reviews {
			if rev.Status.IsActive() {
				stats["reviews_due"]++
			}
		}

	case models.Editor, models.Chair:
		total, err := model.Query[models.Paper]().Count(r)
		if err != nil {
			return nil, err
		}
		stats["papers"] = int64(total)

		pending, err := model.Query[models.Paper]().WhereEq("status", models.StatusReviewed).Count(r)
		if err != nil {
			return nil, err
		}
		stats["pending_decisions"] = int64(pending)

		accepted, err := model.Query[models.Paper]().WhereEq("status", models.StatusAccepted).Count(r)
		if err != nil {
			return nil, err
		}
		stats["accepted_papers"] = int64(accepted)

		if user.Role == models.Chair {
			proposals, err := model.Query[models.Workshop]().WhereEq("status", models.WorkshopProposed).Count(r)
			if err != nil {
				return nil, err
			}
			stats["unread_proposals"] = int64(proposals)
		}
	}

	workshops, err := model.Query[models.Workshop]().WhereEq("status", models.WorkshopAccepted).Count(r)
	if err != nil {
		return nil, err
	}
	stats["active_workshops"] = int64(workshops)

	return stats, nil
}
