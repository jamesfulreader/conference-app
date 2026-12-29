package papers

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/notifications"
)

type AuthorInput struct {
	Name            string  `json:"name"`
	Email           string  `json:"email"`
	Affiliation     *string `json:"affiliation"`
	IsCorresponding bool    `json:"is_corresponding"`
}

func (a *AuthorInput) Rules() validation.Rules {
	return validation.For(a,
		rule.Field(&a.Name, rule.Required, rule.Max(255)),
		rule.Field(&a.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&a.Affiliation, rule.Max(255)),
	)
}

type SubmitPaper struct {
	Title    string        `json:"title"`
	Abstract string        `json:"abstract"`
	Keywords *string       `json:"keywords"`
	TrackID  int64         `json:"track_id"`
	Authors  []AuthorInput `json:"authors"`
	PDF      *web.Upload   `json:"pdf"`
}

func (f *SubmitPaper) Rules(r *web.Request) (validation.Rules, error) {
	maxPDFMB, deadline, err := submissionSettings(r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Abstract, rule.Required),
		rule.Field(&f.Keywords, rule.Max(255)),
		rule.Field(&f.TrackID, rule.Required, model.Exists[models.Track]()),
		rule.Field(&f.Authors, rule.Required, rule.Max(20), exactlyOneCorresponding(f.Authors)),
		rule.Field(&f.PDF,
			rule.Required,
			rule.Mimes("pdf"),
			rule.Max(maxPDFMB*1024),
			beforeDeadline(deadline),
		),
	), nil
}

func submissionSettings(r *web.Request) (int64, *time.Time, error) {
	maxPDFMB := int64(10)

	settings, err := model.Query[models.Settings]().First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return maxPDFMB, nil, nil
		}

		return 0, nil, err
	}

	return settings.MaxPDFMB, settings.SubmissionDeadline, nil
}

func exactlyOneCorresponding(authors []AuthorInput) rule.Func {
	return func(_ context.Context, field validation.Field) error {
		count := 0
		for _, author := range authors {
			if author.IsCorresponding {
				count++
			}
		}

		if count != 1 {
			return field.Fail("Mark exactly one author as the corresponding author.")
		}

		return nil
	}
}

func beforeDeadline(deadline *time.Time) rule.Func {
	return func(ctx context.Context, field validation.Field) error {
		if deadline != nil && date.Now(ctx).After(*deadline) {
			return field.Fail("The submission deadline has passed.")
		}

		return nil
	}
}

type PaperFilters struct {
	TrackID int64  `json:"track_id"`
	Status  string `json:"status"`
}

type ReviewLoad struct {
	PaperID int64 `json:"paper_id"`
	Active  int64 `json:"active"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	filters := PaperFilters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	papers, err := indexQuery(user, filters).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	tracks, err := model.Query[models.Track]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	loads := []ReviewLoad{}
	if user.Role == models.Editor || user.Role == models.Chair {
		loads, err = activeReviewLoads(r, papers)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Papers/Index", inertia.Props{
		"user":         user,
		"papers":       papers,
		"tracks":       tracks,
		"filters":      filters,
		"review_loads": loads,
	})
}

func activeReviewLoads(r *web.Request, papers []models.Paper) ([]ReviewLoad, error) {
	if len(papers) == 0 {
		return []ReviewLoad{}, nil
	}

	ids := make([]int64, 0, len(papers))
	for _, paper := range papers {
		ids = append(ids, paper.ID)
	}

	reviews, err := model.Query[models.Review]().
		WhereIn("paper_id", ids).
		WhereIn("status", models.ActiveReviewStatuses()).
		Get(r)
	if err != nil {
		return nil, err
	}

	counts := map[int64]int64{}
	for _, review := range reviews {
		counts[review.PaperID]++
	}

	loads := make([]ReviewLoad, 0, len(counts))
	for _, paper := range papers {
		if counts[paper.ID] > 0 {
			loads = append(loads, ReviewLoad{PaperID: paper.ID, Active: counts[paper.ID]})
		}
	}

	return loads, nil
}

func indexQuery(user *models.User, filters PaperFilters) *model.Builder[models.Paper] {
	query := model.Query[models.Paper]().
		With("track").
		OrderByDesc("submitted_at").
		OrderByDesc("id")

	if user.Role != models.Editor && user.Role != models.Chair {
		query = query.WhereEq("submitted_by", user.ID)
	}

	if filters.TrackID != 0 {
		query = query.WhereEq("track_id", filters.TrackID)
	}

	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}

	return query
}

func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	tracks, err := model.Query[models.Track]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Papers/Create", inertia.Props{
		"user":   user,
		"tracks": tracks,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SubmitPaper]()
	if err != nil {
		return web.Fail(err)
	}

	filePath, err := form.PDF.Store(r, storage.From(r), "papers")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	paper := models.Paper{
		TrackID:     form.TrackID,
		SubmittedBy: user.ID,
		Title:       form.Title,
		Abstract:    form.Abstract,
		Keywords:    form.Keywords,
		FilePath:    filePath,
		Status:      models.StatusSubmitted,
		SubmittedAt: date.Now(r),
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &paper); err != nil {
			return err
		}

		for i, author := range form.Authors {
			row := models.PaperAuthor{
				PaperID:         paper.ID,
				Name:            author.Name,
				Email:           author.Email,
				Affiliation:     author.Affiliation,
				IsCorresponding: author.IsCorresponding,
				Position:        int64(i + 1),
			}
			if err := model.Create(ctx, &row); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	for _, author := range form.Authors {
		if !author.IsCorresponding {
			continue
		}

		err := notification.Send(r, notifications.PaperSubmitted{Paper: paper}, notification.Routes{
			"mail": mail.Addr(author.Email, author.Name),
		})
		if err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", "Paper submitted. A confirmation email was sent to the corresponding author.")

	return web.RedirectRoute("papers.show", "paper", paper.ID)
}

func Show(r *web.Request) *web.Response {
	paper, err := model.FromRoute[models.Paper](r, "paper")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewPaper(&paper)); err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &paper, "track", "authors"); err != nil {
		return web.Fail(err)
	}

	history, err := statusHistory(r, paper.ID)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"user":    models.CurrentUser(r),
		"paper":   paper,
		"history": history,
	}

	if user := models.CurrentUser(r); user.Role == models.Editor || user.Role == models.Chair {
		reviews, err := model.Query[models.Review]().
			WhereEq("paper_id", paper.ID).
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		props["reviews"] = reviews
	}

	return inertia.Render("Papers/Show", props)
}

// statusHistory lists every transition this paper has been through, oldest first.
func statusHistory(r *web.Request, paperID int64) ([]models.PaperStatusEvent, error) {
	events, err := model.Query[models.PaperStatusEvent]().
		WhereEq("paper_id", paperID).
		With("actor").
		OrderBy("id").
		Get(r)
	if err != nil {
		return nil, err
	}

	if len(events) == 0 {
		return nil, nil
	}
	return events, nil
}

// Destroy withdraws a paper from the review process.
func Destroy(r *web.Request) *web.Response {
	paper, err := model.FromRoute[models.Paper](r, "paper")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.WithdrawPaper(&paper)); err != nil {
		return web.Fail(err)
	}

	if !models.CanTransition(paper.Status, models.StatusWithdrawn) {
		var errs validation.Errors
		errs.Add("paper", "This paper can no longer be withdrawn.")
		return web.InvalidErrors(errs)
	}

	actor := models.CurrentUser(r)
	if err := models.Transition(r, &paper, models.StatusWithdrawn, actor, nil); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Paper withdrawn.")

	return web.RedirectRoute("papers.show", "paper", paper.ID)
}

func File(r *web.Request) *web.Response {
	paper, err := model.FromRoute[models.Paper](r, "paper")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewPaperFile(&paper)); err != nil {
		return web.Fail(err)
	}

	return web.DiskFile(storage.From(r), paper.FilePath)
}
