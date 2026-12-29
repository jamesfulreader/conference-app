package paperdecisions

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/notifications"
)

type DecisionForm struct {
	Decision string  `json:"decision"`
	Note     *string `json:"note"`
}

func (f *DecisionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Decision,
			rule.Required,
			rule.In("accept", "reject", "revise"),
		),
		rule.Field(&f.Note, rule.Max(10000)),
	)
}

type AuthorBrief struct {
	Name   string  `json:"name"`
	Email  string  `json:"email"`
	IsCorr bool    `json:"is_corresponding"`
	Affil  *string `json:"affiliation"`
}

type ReviewBrief struct {
	Recommendation   *string `json:"recommendation"`
	CommentsToAuthor *string `json:"comments_to_author"`
}

func Create(r *web.Request) *web.Response {
	paper, err := model.FromRoute[models.Paper](r, "paper")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DecidePaper(&paper)); err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &paper, "track", "authors"); err != nil {
		return web.Fail(err)
	}

	authors := make([]AuthorBrief, 0, len(paper.Authors))
	for _, a := range paper.Authors {
		authors = append(authors, AuthorBrief{
			Name: a.Name, Email: a.Email, IsCorr: a.IsCorresponding, Affil: a.Affiliation,
		})
	}

	reviews, err := reviewBriefs(r, paper.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("PaperDecisions/Create", inertia.Props{
		"user":    models.CurrentUser(r),
		"paper":   paper,
		"authors": authors,
		"reviews": reviews,
	})
}

func Store(r *web.Request) *web.Response {
	paper, err := model.FromRoute[models.Paper](r, "paper")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DecidePaper(&paper)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DecisionForm]()
	if err != nil {
		return web.Fail(err)
	}

	to, ok := decisionTarget(form.Decision)
	if !ok {
		var errs validation.Errors
		errs.Add("decision", "Invalid decision.")
		return web.InvalidErrors(errs)
	}

	if !models.CanTransition(paper.Status, to) {
		var errs validation.Errors
		errs.Add("paper", "This paper is not open for that decision.")
		return web.InvalidErrors(errs)
	}

	actor := models.CurrentUser(r)

	var notePtr *string
	if form.Note != nil && *form.Note != "" {
		notePtr = form.Note
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if notePtr != nil {
			paper.DecisionNote = notePtr
		}
		if err := model.Save(ctx, &paper); err != nil {
			return err
		}
		return models.Transition(ctx, &paper, to, actor, notePtr)
	})
	if err != nil {
		return web.Fail(err)
	}

	comments, err := aggregateCommentsToAuthor(r, paper.ID)
	if err != nil {
		return web.Fail(err)
	}

	editorNote := ""
	if form.Note != nil {
		editorNote = *form.Note
	}

	if err := notifyAuthor(r, &paper, form.Decision, editorNote, comments); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Decision recorded and the corresponding author has been notified.")

	return web.RedirectRoute("papers.show", "paper", paper.ID)
}

func decisionTarget(decision string) (models.PaperStatus, bool) {
	switch decision {
	case "accept":
		return models.StatusAccepted, true
	case "reject":
		return models.StatusRejected, true
	case "revise":
		return models.StatusReturned, true
	}
	return "", false
}

// aggregateCommentsToAuthor joins every submitted review's comments_to_author
// so the editor sees them when drafting the decision and the author only
// receives them — no reviewer names.
func aggregateCommentsToAuthor(r *web.Request, paperID int64) (string, error) {
	reviews, err := model.Query[models.Review]().
		WhereEq("paper_id", paperID).
		WhereEq("status", models.ReviewSubmitted).
		OrderBy("id").
		Get(r)
	if err != nil {
		return "", err
	}

	out := ""
	for _, review := range reviews {
		if review.CommentsToAuthor == nil || *review.CommentsToAuthor == "" {
			continue
		}
		if out != "" {
			out += "\n\n---\n\n"
		}
		out += *review.CommentsToAuthor
	}
	return out, nil
}

func reviewBriefs(r *web.Request, paperID int64) ([]ReviewBrief, error) {
	reviews, err := model.Query[models.Review]().
		WhereEq("paper_id", paperID).
		WhereEq("status", models.ReviewSubmitted).
		OrderBy("id").
		Get(r)
	if err != nil {
		return nil, err
	}

	rows := make([]ReviewBrief, 0, len(reviews))
	for _, review := range reviews {
		rec := ""
		if review.Recommendation != nil {
			rec = string(*review.Recommendation)
		}
		rows = append(rows, ReviewBrief{
			Recommendation:   &rec,
			CommentsToAuthor: review.CommentsToAuthor,
		})
	}
	return rows, nil
}

func notifyAuthor(r *web.Request, paper *models.Paper, decision, editorNote, comments string) error {
	corresponding, err := model.Query[models.PaperAuthor]().
		WhereEq("paper_id", paper.ID).
		WhereEq("is_corresponding", true).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil
		}
		return err
	}

	return notification.Send(r, notifications.PaperDecision{
		Paper:            *paper,
		Decision:         decision,
		EditorNote:       editorNote,
		CommentsToAuthor: comments,
	}, notification.Routes{
		"mail": mail.Addr(corresponding.Email, corresponding.Name),
	})
}
