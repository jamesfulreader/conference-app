package scheduleentries

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type AssignForm struct {
	PaperID int64 `json:"paper_id"`
}

func (f *AssignForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PaperID, rule.Required, model.Exists[models.Paper]()),
	)
}

func Show(r *web.Request) *web.Response {
	session, err := model.FromRoute[models.ProgramSession](r, "session")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageProgramSessions(&session)); err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &session, "track", "venue", "schedule_entries"); err != nil {
		return web.Fail(err)
	}

	entries := session.ScheduleEntries
	if entries == nil {
		entries = []models.ScheduleEntry{}
	}

	assigned := map[int64]bool{}
	paperIDs := make([]int64, 0, len(entries))
	for _, e := range entries {
		assigned[e.PaperID] = true
		paperIDs = append(paperIDs, e.PaperID)
	}

	assignedPapers := []models.Paper{}
	if len(paperIDs) > 0 {
		var err error
		assignedPapers, err = model.Query[models.Paper]().
			WhereIn("id", paperIDs).
			With("authors").
			OrderBy("title").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	availablePapers, err := model.Query[models.Paper]().
		WhereEq("status", models.StatusAccepted).
		With("authors").
		OrderBy("title").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	filtered := make([]models.Paper, 0, len(availablePapers))
	for _, p := range availablePapers {
		if !assigned[p.ID] {
			filtered = append(filtered, p)
		}
	}

	return inertia.Render("ScheduleEntries/Show", inertia.Props{
		"user":            models.CurrentUser(r),
		"session":         session,
		"entries":         entries,
		"assigned_papers": assignedPapers,
		"available":       filtered,
	})
}

func Store(r *web.Request) *web.Response {
	session, err := model.FromRoute[models.ProgramSession](r, "session")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageProgramSessions(&session)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AssignForm]()
	if err != nil {
		return web.Fail(err)
	}

	paper, err := model.Find[models.Paper](r, form.PaperID)
	if err != nil {
		return web.Fail(err)
	}

	if paper.Status != models.StatusAccepted {
		var errs validation.Errors
		errs.Add("paper_id", "Only accepted papers can be scheduled.")
		return web.InvalidErrors(errs)
	}

	next, err := nextPosition(r, session.ID)
	if err != nil {
		return web.Fail(err)
	}

	entry := models.ScheduleEntry{
		ProgramSessionID: session.ID,
		PaperID:          form.PaperID,
		Position:         next,
	}
	if err := model.Create(r, &entry); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Paper added to the session.")

	return web.RedirectRoute("scheduleentries.show", "session", session.ID)
}

func Destroy(r *web.Request) *web.Response {
	session, err := model.FromRoute[models.ProgramSession](r, "session")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageProgramSessions(&session)); err != nil {
		return web.Fail(err)
	}

	entryID, _ := r.PathInt("entry")

	entry, err := model.Find[models.ScheduleEntry](r, entryID)
	if err != nil {
		return web.Fail(err)
	}

	if entry.ProgramSessionID != session.ID {
		return web.Abort(404)
	}

	if err := model.Delete(r, &entry); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Paper removed from the session.")

	return web.RedirectRoute("scheduleentries.show", "session", session.ID)
}

func nextPosition(r *web.Request, sessionID int64) (int64, error) {
	count, err := model.Query[models.ScheduleEntry]().
		WhereEq("program_session_id", sessionID).
		Count(r)
	if err != nil {
		return 0, err
	}
	return int64(count), nil
}
