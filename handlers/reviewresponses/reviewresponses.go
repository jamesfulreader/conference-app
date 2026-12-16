package reviewresponses

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// StoreResponse is the reviewer's answer to an assignment: accept it or
// decline it with a reason (for example a conflict of interest).
type StoreResponse struct {
	Status        models.ReviewStatus `json:"status"`
	DeclineReason *string             `json:"decline_reason"`
}

func (f *StoreResponse) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.ReviewAccepted, models.ReviewDeclined)),
		rule.Field(&f.DeclineReason, rule.Max(1000)),
	)
}

func Store(r *web.Request) *web.Response {
	review, err := model.FromRoute[models.Review](r, "review")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.RespondToReview(&review)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreResponse]()
	if err != nil {
		return web.Fail(err)
	}

	if invalid := checkResponse(&review, &form); len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	review.Status = form.Status
	if form.Status == models.ReviewDeclined {
		review.DeclineReason = form.DeclineReason
	}

	if err := model.Save(r, &review); err != nil {
		return web.Fail(err)
	}

	if form.Status == models.ReviewDeclined {
		inertia.Flash(r, "status", "Assignment declined. The editors can now assign a replacement reviewer.")
	} else {
		inertia.Flash(r, "status", "Assignment accepted. You can now write your review.")
	}

	return web.RedirectRoute("reviews.show", "review", review.ID)
}

func checkResponse(review *models.Review, form *StoreResponse) validation.Errors {
	var invalid validation.Errors

	if review.Status != models.ReviewAssigned && review.Status != models.ReviewAccepted {
		invalid.Add("review", "This assignment has already been answered.")
		return invalid
	}

	if form.Status == models.ReviewDeclined {
		if form.DeclineReason == nil || strings.TrimSpace(*form.DeclineReason) == "" {
			invalid.Add("decline_reason", "Give a reason for declining this assignment.")
		}
	}

	return invalid
}
