package reviews

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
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

// PaperBrief carries the submission details a reviewer may see. Blind review
// means no author names, emails or affiliations ever reach these props.
type PaperBrief struct {
	ID        int64   `json:"id"`
	Title     string  `json:"title"`
	Abstract  string  `json:"abstract"`
	Keywords  *string `json:"keywords"`
	TrackName string  `json:"track_name"`
}

type MyReview struct {
	ID          int64               `json:"id"`
	Status      models.ReviewStatus `json:"status"`
	DueAt       time.Time           `json:"due_at"`
	SubmittedAt *time.Time          `json:"submitted_at"`
	Paper       PaperBrief          `json:"paper"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	rows, err := model.Query[models.Review]().
		WhereEq("reviewer_id", user.ID).
		With("paper.track").
		OrderBy("due_at").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	reviews := make([]MyReview, 0, len(rows))
	for i := range rows {
		reviews = append(reviews, myReviewRow(&rows[i]))
	}

	return inertia.Render("Reviews/Index", inertia.Props{
		"user":    user,
		"reviews": reviews,
	})
}

func Show(r *web.Request) *web.Response {
	review, err := model.FromRoute[models.Review](r, "review")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewReview(&review)); err != nil {
		return web.Fail(err)
	}

	paper, err := model.Find[models.Paper](r, review.PaperID)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &paper, "track"); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reviews/Show", inertia.Props{
		"user":   models.CurrentUser(r),
		"review": review,
		"paper":  paperBrief(&paper),
	})
}

type UpdateReview struct {
	OriginalityScore             int64                 `json:"originality_score"`
	TechnicalQualityScore        int64                 `json:"technical_quality_score"`
	RelevanceScore               int64                 `json:"relevance_score"`
	PresentationScore            int64                 `json:"presentation_score"`
	Recommendation               models.Recommendation `json:"recommendation"`
	CommentsToAuthor             *string               `json:"comments_to_author"`
	ConfidentialCommentsToEditor *string               `json:"confidential_comments_to_editor"`
}

func (f *UpdateReview) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OriginalityScore, rule.Required, rule.Between(1, 5)),
		rule.Field(&f.TechnicalQualityScore, rule.Required, rule.Between(1, 5)),
		rule.Field(&f.RelevanceScore, rule.Required, rule.Between(1, 5)),
		rule.Field(&f.PresentationScore, rule.Required, rule.Between(1, 5)),
		rule.Field(&f.Recommendation,
			rule.Required,
			rule.In(models.RecommendAccept, models.RecommendRevise, models.RecommendReject),
		),
		rule.Field(&f.CommentsToAuthor, rule.Max(10000)),
		rule.Field(&f.ConfidentialCommentsToEditor, rule.Max(10000)),
	)
}

func Update(r *web.Request) *web.Response {
	review, err := model.FromRoute[models.Review](r, "review")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateReview(&review)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateReview]()
	if err != nil {
		return web.Fail(err)
	}

	if invalid := checkReviewEditable(r, &review); len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	review.OriginalityScore = &form.OriginalityScore
	review.TechnicalQualityScore = &form.TechnicalQualityScore
	review.RelevanceScore = &form.RelevanceScore
	review.PresentationScore = &form.PresentationScore
	recommendation := form.Recommendation
	review.Recommendation = &recommendation
	review.CommentsToAuthor = form.CommentsToAuthor
	review.ConfidentialCommentsToEditor = form.ConfidentialCommentsToEditor

	if review.Status != models.ReviewSubmitted {
		review.Status = models.ReviewSubmitted
		now := date.Now(r)
		review.SubmittedAt = &now
	}

	if err := model.Save(r, &review); err != nil {
		return web.Fail(err)
	}

	if err := completePaperIfReviewed(r, &review); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Review submitted. You can update it until the due date.")

	return web.RedirectRoute("reviews.show", "review", review.ID)
}

// completePaperIfReviewed moves a paper to reviewed once both of its active
// reviews are submitted, and lets the editors know a decision is due.
func completePaperIfReviewed(r *web.Request, review *models.Review) error {
	submitted, err := model.Query[models.Review]().
		WhereEq("paper_id", review.PaperID).
		WhereEq("status", models.ReviewSubmitted).
		Count(r)
	if err != nil {
		return err
	}

	if submitted < reviewsPerPaper {
		return nil
	}

	paper, err := model.Find[models.Paper](r, review.PaperID)
	if err != nil {
		return err
	}

	if !models.CanTransition(paper.Status, models.StatusReviewed) {
		return nil
	}

	if err := models.Transition(r, &paper, models.StatusReviewed, nil, nil); err != nil {
		return err
	}

	return notifyEditors(r, &paper)
}

func notifyEditors(r *web.Request, paper *models.Paper) error {
	editors, err := model.Query[models.User]().
		WhereIn("role", []models.Role{models.Editor, models.Chair}).
		OrderBy("id").
		Get(r)
	if err != nil {
		return err
	}

	for _, editor := range editors {
		err := notification.Send(r, notifications.PaperReviewed{Paper: *paper}, notification.Routes{
			"mail": mail.Addr(editor.Email, editor.Name),
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func checkReviewEditable(ctx context.Context, review *models.Review) validation.Errors {
	var invalid validation.Errors

	switch review.Status {
	case models.ReviewAccepted, models.ReviewSubmitted:
	case models.ReviewDeclined:
		invalid.Add("review", "This assignment was declined.")
		return invalid
	default:
		invalid.Add("review", "Accept the assignment before submitting a review.")
		return invalid
	}

	if date.Now(ctx).After(review.DueAt) {
		invalid.Add("review", "The review deadline has passed.")
	}

	return invalid
}

func myReviewRow(review *models.Review) MyReview {
	row := MyReview{
		ID:          review.ID,
		Status:      review.Status,
		DueAt:       review.DueAt,
		SubmittedAt: review.SubmittedAt,
	}

	if review.RelationLoaded("paper") && review.Paper != nil {
		row.Paper = paperBrief(review.Paper)
	}

	return row
}

func paperBrief(paper *models.Paper) PaperBrief {
	name := ""
	if paper.RelationLoaded("track") && paper.Track != nil {
		name = paper.Track.Name
	}

	return PaperBrief{
		ID:        paper.ID,
		Title:     paper.Title,
		Abstract:  paper.Abstract,
		Keywords:  paper.Keywords,
		TrackName: name,
	}
}
