package reviews

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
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

const (
	reviewsPerPaper      = 2
	maxActiveReviews     = 4
	reviewWindowDaysFall = 21
)

type AssignReviewers struct {
	ReviewerIDs []int64 `json:"reviewer_ids"`
}

func (f *AssignReviewers) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ReviewerIDs, rule.Required, rule.Max(reviewsPerPaper), distinctIDs(f.ReviewerIDs)),
	)
}

type Candidate struct {
	ID            int64    `json:"id"`
	Name          string   `json:"name"`
	Email         string   `json:"email"`
	Tracks        []string `json:"tracks"`
	ActiveReviews int64    `json:"active_reviews"`
	Conflicted    bool     `json:"conflicted"`
	TrackMatch    bool     `json:"track_match"`
}

type Assignment struct {
	ReviewerName string              `json:"reviewer_name"`
	Status       models.ReviewStatus `json:"status"`
	DueAt        time.Time           `json:"due_at"`
}

func Create(r *web.Request) *web.Response {
	paper, err := model.FromRoute[models.Paper](r, "paper")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.AssignReviewers(&paper)); err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &paper, "track"); err != nil {
		return web.Fail(err)
	}

	candidates, err := candidateRows(r, &paper)
	if err != nil {
		return web.Fail(err)
	}

	assignments, err := assignmentRows(r, paper.ID)
	if err != nil {
		return web.Fail(err)
	}

	open, err := openSlots(r, paper.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reviews/Create", inertia.Props{
		"user":        models.CurrentUser(r),
		"paper":       paper,
		"reviewers":   candidates,
		"assignments": assignments,
		"open_slots":  open,
	})
}

func Store(r *web.Request) *web.Response {
	paper, err := model.FromRoute[models.Paper](r, "paper")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.AssignReviewers(&paper)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AssignReviewers]()
	if err != nil {
		return web.Fail(err)
	}

	reviewers, invalid, err := checkAssignment(r, &paper, form.ReviewerIDs)
	if err != nil {
		return web.Fail(err)
	}

	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	dueAt, err := reviewDueDate(r)
	if err != nil {
		return web.Fail(err)
	}

	assigned := make([]models.Review, 0, len(reviewers))
	err = db.Transaction(r, func(ctx context.Context) error {
		for _, reviewer := range reviewers {
			review := models.Review{
				PaperID:    paper.ID,
				ReviewerID: reviewer.ID,
				Status:     models.ReviewAssigned,
				DueAt:      dueAt,
			}
			if err := model.Create(ctx, &review); err != nil {
				return err
			}

			assigned = append(assigned, review)
		}

		if models.CanTransition(paper.Status, models.StatusUnderReview) {
			return models.Transition(ctx, &paper, models.StatusUnderReview, nil, nil)
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	for i, reviewer := range reviewers {
		err := notification.Send(r, notifications.ReviewAssigned{Paper: paper, Review: assigned[i]}, notification.Routes{
			"mail": mail.Addr(reviewer.Email, reviewer.Name),
		})
		if err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", "Reviewers assigned. Both reviewers have been notified.")

	return web.RedirectRoute("papers.show", "paper", paper.ID)
}

func distinctIDs(ids []int64) rule.Func {
	return func(_ context.Context, field validation.Field) error {
		seen := map[int64]bool{}
		for _, id := range ids {
			if seen[id] {
				return field.Fail("Select two different reviewers.")
			}

			seen[id] = true
		}

		return nil
	}
}

func checkAssignment(r *web.Request, paper *models.Paper, reviewerIDs []int64) ([]models.User, validation.Errors, error) {
	var invalid validation.Errors

	if paper.Status != models.StatusSubmitted && paper.Status != models.StatusUnderReview {
		invalid.Add("paper", "This paper is not open for reviewer assignment.")
	}

	existing, err := model.Query[models.Review]().WhereEq("paper_id", paper.ID).Get(r)
	if err != nil {
		return nil, invalid, err
	}

	active := 0
	already := map[int64]bool{}
	for _, review := range existing {
		if review.Status.IsActive() {
			active++
		}

		already[review.ReviewerID] = true
	}

	open := reviewsPerPaper - active
	if open <= 0 {
		invalid.Add("paper", "This paper already has its two reviewers.")
	} else if len(reviewerIDs) != open {
		if open == 1 {
			invalid.Add("reviewer_ids", "Select one reviewer to fill the open slot.")
		} else {
			invalid.Add("reviewer_ids", "Select exactly two reviewers.")
		}
	}

	reviewers, err := model.Query[models.User]().WhereIn("id", reviewerIDs).Get(r)
	if err != nil {
		return nil, invalid, err
	}

	if len(reviewers) != len(reviewerIDs) {
		invalid.Add("reviewer_ids", "One or more selected reviewers do not exist.")
	}

	conflicts, err := conflictEmails(r, paper)
	if err != nil {
		return nil, invalid, err
	}

	loads, err := activeLoads(r)
	if err != nil {
		return nil, invalid, err
	}

	for _, reviewer := range reviewers {
		if reviewer.Role != models.Reviewer {
			invalid.Add("reviewer_ids", fmt.Sprintf("%s is not a reviewer.", reviewer.Name))
			continue
		}

		if conflicts[reviewer.Email] {
			invalid.Add("reviewer_ids", "A reviewer cannot review their own paper or a paper they co-authored.")
			continue
		}

		if already[reviewer.ID] {
			invalid.Add("reviewer_ids", "A reviewer can only be assigned to a paper once.")
			continue
		}

		if loads[reviewer.ID] >= maxActiveReviews {
			invalid.Add("reviewer_ids", fmt.Sprintf("%s already has %d active reviews.", reviewer.Name, maxActiveReviews))
		}
	}

	return reviewers, invalid, nil
}

func openSlots(r *web.Request, paperID int64) (int, error) {
	active, err := model.Query[models.Review]().
		WhereEq("paper_id", paperID).
		WhereIn("status", models.ActiveReviewStatuses()).
		Count(r)
	if err != nil {
		return 0, err
	}

	return reviewsPerPaper - active, nil
}

func reviewDueDate(r *web.Request) (time.Time, error) {
	windowDays := int64(reviewWindowDaysFall)

	settings, err := model.Query[models.Settings]().First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return date.Now(r).AddDate(0, 0, int(windowDays)), nil
		}

		return time.Time{}, err
	}

	if settings.ReviewWindowDays > 0 {
		windowDays = settings.ReviewWindowDays
	}

	return date.Now(r).AddDate(0, 0, int(windowDays)), nil
}

func candidateRows(r *web.Request, paper *models.Paper) ([]Candidate, error) {
	reviewers, err := model.Query[models.User]().
		WhereEq("role", models.Reviewer).
		With("reviewer_tracks.track").
		OrderBy("name").
		Get(r)
	if err != nil {
		return nil, err
	}

	loads, err := activeLoads(r)
	if err != nil {
		return nil, err
	}

	conflicts, err := conflictEmails(r, paper)
	if err != nil {
		return nil, err
	}

	rows := make([]Candidate, 0, len(reviewers))
	for _, reviewer := range reviewers {
		tracks := make([]string, 0, len(reviewer.ReviewerTracks))
		trackMatch := false
		for _, link := range reviewer.ReviewerTracks {
			if !link.RelationLoaded("track") || link.Track == nil {
				continue
			}

			tracks = append(tracks, link.Track.Name)
			if link.TrackID == paper.TrackID {
				trackMatch = true
			}
		}

		rows = append(rows, Candidate{
			ID:            reviewer.ID,
			Name:          reviewer.Name,
			Email:         reviewer.Email,
			Tracks:        tracks,
			ActiveReviews: loads[reviewer.ID],
			Conflicted:    conflicts[reviewer.Email],
			TrackMatch:    trackMatch,
		})
	}

	return rows, nil
}

func assignmentRows(r *web.Request, paperID int64) ([]Assignment, error) {
	reviews, err := model.Query[models.Review]().
		WhereEq("paper_id", paperID).
		With("reviewer").
		OrderBy("id").
		Get(r)
	if err != nil {
		return nil, err
	}

	rows := make([]Assignment, 0, len(reviews))
	for _, review := range reviews {
		name := ""
		if review.RelationLoaded("reviewer") && review.Reviewer != nil {
			name = review.Reviewer.Name
		}

		rows = append(rows, Assignment{
			ReviewerName: name,
			Status:       review.Status,
			DueAt:        review.DueAt,
		})
	}

	return rows, nil
}

func conflictEmails(r *web.Request, paper *models.Paper) (map[string]bool, error) {
	emails := map[string]bool{}

	submitter, err := model.Find[models.User](r, paper.SubmittedBy)
	if err != nil {
		return nil, err
	}

	emails[submitter.Email] = true

	authors, err := model.Query[models.PaperAuthor]().WhereEq("paper_id", paper.ID).Get(r)
	if err != nil {
		return nil, err
	}

	for _, author := range authors {
		emails[author.Email] = true
	}

	return emails, nil
}

func activeLoads(r *web.Request) (map[int64]int64, error) {
	reviews, err := model.Query[models.Review]().
		WhereIn("status", models.ActiveReviewStatuses()).
		Get(r)
	if err != nil {
		return nil, err
	}

	loads := map[int64]int64{}
	for _, review := range reviews {
		loads[review.ReviewerID]++
	}

	return loads, nil
}
