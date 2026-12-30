package workshops

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type WorkshopForm struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Capacity    int64   `json:"capacity"`
}

func (f *WorkshopForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Capacity, rule.Required, rule.Min(1), rule.Max(1000)),
	)
}

type DecisionForm struct {
	Decision string  `json:"decision"`
	Note     *string `json:"note"`
}

func (f *DecisionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Decision, rule.Required, rule.In("accept", "reject")),
		rule.Field(&f.Note, rule.Max(10000)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	query := model.Query[models.Workshop]().With("proposer")
	if user.Role != models.Chair {
		query = query.WhereEq("status", models.WorkshopAccepted)
	}

	workshops, err := query.OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	counts, err := enrollmentCounts(r, workshops)
	if err != nil {
		return web.Fail(err)
	}

	enrolled, err := enrolledWorkshopIDs(r, user.ID, workshops)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Workshops/Index", inertia.Props{
		"user":         user,
		"workshops":    workshops,
		"counts":       counts,
		"enrolled_ids": enrolled,
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Workshops/Create", inertia.Props{"user": models.CurrentUser(r)})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form, err := r.Validate[WorkshopForm]()
	if err != nil {
		return web.Fail(err)
	}

	workshop := models.Workshop{
		ProposerID:  user.ID,
		Title:       form.Title,
		Description: form.Description,
		Capacity:    form.Capacity,
		Status:      models.WorkshopProposed,
	}
	if err := model.Create(r, &workshop); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Workshop proposed.")

	return web.RedirectRoute("workshops.index")
}

func Decide(r *web.Request) *web.Response {
	workshop, err := model.FromRoute[models.Workshop](r, "workshop")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DecideWorkshop(&workshop)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DecisionForm]()
	if err != nil {
		return web.Fail(err)
	}

	switch form.Decision {
	case "accept":
		workshop.Status = models.WorkshopAccepted
	case "reject":
		workshop.Status = models.WorkshopRejected
	}

	if err := model.Save(r, &workshop); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Workshop decision recorded.")

	return web.RedirectRoute("workshops.index")
}

func Enroll(r *web.Request) *web.Response {
	workshop, err := model.FromRoute[models.Workshop](r, "workshop")
	if err != nil {
		return web.Fail(err)
	}

	if workshop.Status != models.WorkshopAccepted {
		var errs validation.Errors
		errs.Add("workshop", "This workshop is not open for enrolment.")
		return web.InvalidErrors(errs)
	}

	user := models.CurrentUser(r)

	count, err := model.Query[models.WorkshopEnrollment]().
		WhereEq("workshop_id", workshop.ID).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if int64(count) >= workshop.Capacity {
		var errs validation.Errors
		errs.Add("workshop", "This workshop is full.")
		return web.InvalidErrors(errs)
	}

	already, err := model.Query[models.WorkshopEnrollment]().
		WhereEq("workshop_id", workshop.ID).
		WhereEq("user_id", user.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if already {
		var errs validation.Errors
		errs.Add("workshop", "You are already enrolled in this workshop.")
		return web.InvalidErrors(errs)
	}

	enrollment := models.WorkshopEnrollment{
		WorkshopID: workshop.ID,
		UserID:     user.ID,
	}
	if err := model.Create(r, &enrollment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "You are enrolled.")

	return web.RedirectRoute("workshops.index")
}

func Withdraw(r *web.Request) *web.Response {
	workshop, err := model.FromRoute[models.Workshop](r, "workshop")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	enrollment, err := model.Query[models.WorkshopEnrollment]().
		WhereEq("workshop_id", workshop.ID).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &enrollment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "You are no longer enrolled in this workshop.")

	return web.RedirectRoute("workshops.index")
}

func enrollmentCounts(r *web.Request, workshops []models.Workshop) (map[int64]int64, error) {
	counts := map[int64]int64{}
	if len(workshops) == 0 {
		return counts, nil
	}

	ids := make([]int64, 0, len(workshops))
	for _, w := range workshops {
		ids = append(ids, w.ID)
	}

	enrollments, err := model.Query[models.WorkshopEnrollment]().
		WhereIn("workshop_id", ids).
		Get(r)
	if err != nil {
		return nil, err
	}

	for _, e := range enrollments {
		counts[e.WorkshopID]++
	}

	return counts, nil
}

func enrolledWorkshopIDs(r *web.Request, userID int64, workshops []models.Workshop) (map[int64]bool, error) {
	enrolled := map[int64]bool{}
	if len(workshops) == 0 {
		return enrolled, nil
	}

	ids := make([]int64, 0, len(workshops))
	for _, w := range workshops {
		ids = append(ids, w.ID)
	}

	rows, err := model.Query[models.WorkshopEnrollment]().
		WhereIn("workshop_id", ids).
		WhereEq("user_id", userID).
		Get(r)
	if err != nil {
		return nil, err
	}

	for _, e := range rows {
		enrolled[e.WorkshopID] = true
	}

	return enrolled, nil
}
