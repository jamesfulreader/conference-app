package program

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	sessions, err := model.Query[models.ProgramSession]().
		With("track", "venue", "schedule_entries").
		OrderBy("starts_at").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	sessionIDs := make([]int64, 0, len(sessions))
	for _, s := range sessions {
		sessionIDs = append(sessionIDs, s.ID)
	}

	paperIDs := map[int64]bool{}
	for _, s := range sessions {
		for _, e := range s.ScheduleEntries {
			paperIDs[e.PaperID] = true
		}
	}

	allPaperIDs := make([]int64, 0, len(paperIDs))
	for id := range paperIDs {
		allPaperIDs = append(allPaperIDs, id)
	}

	papers := map[int64]models.Paper{}
	if len(allPaperIDs) > 0 {
		rows, err := model.Query[models.Paper]().
			WhereIn("id", allPaperIDs).
			With("authors").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, p := range rows {
			papers[p.ID] = p
		}
	}

	return inertia.Render("Program/Show", inertia.Props{
		"user":     models.CurrentUser(r),
		"sessions": sessions,
		"papers":   papers,
	})
}
