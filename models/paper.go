package models

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type PaperStatus string

const (
	StatusSubmitted   PaperStatus = "submitted"
	StatusUnderReview PaperStatus = "under_review"
	StatusReviewed    PaperStatus = "reviewed"
	StatusAccepted    PaperStatus = "accepted"
	StatusRejected    PaperStatus = "rejected"
	StatusReturned    PaperStatus = "returned"
	StatusCameraReady PaperStatus = "camera_ready"
	StatusWithdrawn   PaperStatus = "withdrawn"
)

type Paper struct {
	model.Model

	ID              int64       `json:"id"`
	TrackID         int64       `json:"track_id"`
	SubmittedBy     int64       `json:"submitted_by"`
	Title           string      `json:"title"`
	Abstract        string      `json:"abstract"`
	Keywords        *string     `json:"keywords"`
	FilePath        string      `json:"file_path"`
	CameraReadyPath *string     `json:"camera_ready_path"`
	Status          PaperStatus `json:"status" db:",default"`
	DecisionNote    *string     `json:"decision_note"`
	SubmittedAt     time.Time   `json:"submitted_at"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`

	User    *User         `json:"user,omitzero" model:"belongs_to,foreign_key=submitted_by"`
	Track   *Track        `json:"track,omitzero" model:"belongs_to"`
	Authors []PaperAuthor `json:"authors,omitzero" model:"has_many"`
	Reviews []Review      `json:"reviews,omitzero" model:"has_many"`
}

// CanTransition reports whether a paper may move from one status to another.
// Every status change in the application must go through this check.
func CanTransition(from, to PaperStatus) bool {
	switch from {
	case StatusSubmitted:
		return to == StatusUnderReview || to == StatusWithdrawn
	case StatusUnderReview:
		return to == StatusReviewed || to == StatusWithdrawn
	case StatusReviewed:
		return to == StatusAccepted || to == StatusRejected || to == StatusReturned || to == StatusWithdrawn
	case StatusReturned:
		return to == StatusSubmitted || to == StatusWithdrawn
	case StatusAccepted:
		return to == StatusCameraReady || to == StatusWithdrawn
	default:
		return false
	}
}

// Transition moves a paper to a new status through CanTransition, persisting the
// change and appending a row to paper_status_events so the life cycle has an
// audit trail. The optional note is stored on the history row.
func Transition(ctx context.Context, paper *Paper, to PaperStatus, actor *User, note *string) error {
	if !CanTransition(paper.Status, to) {
		return fmt.Errorf("illegal transition from %s to %s", paper.Status, to)
	}

	from := paper.Status
	paper.Status = to
	if err := model.Save(ctx, paper); err != nil {
		return err
	}

	var actorID *int64
	if actor != nil {
		id := actor.ID
		actorID = &id
	}

	event := PaperStatusEvent{
		PaperID:    paper.ID,
		ActorID:    actorID,
		FromStatus: &from,
		ToStatus:   to,
		Note:       note,
	}
	return model.Create(ctx, &event)
}

// IsActive reports whether the paper is still moving through the life cycle.
// Only active papers may be withdrawn.
func (s PaperStatus) IsActive() bool {
	switch s {
	case StatusSubmitted, StatusUnderReview, StatusReviewed, StatusReturned, StatusAccepted:
		return true
	default:
		return false
	}
}

func ViewPaper(paper *Paper) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.Role == Editor || user.Role == Chair {
			return auth.Allow(true)
		}

		return auth.Allow(user.ID == paper.SubmittedBy)
	}
}

// ViewPaperFile allows assigned reviewers to download the submission too,
// on top of the people who may view the paper itself.
func ViewPaperFile(paper *Paper) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.Role == Editor || user.Role == Chair || user.ID == paper.SubmittedBy {
			return auth.Allow(true)
		}

		assigned, err := model.Query[Review]().
			WhereEq("paper_id", paper.ID).
			WhereEq("reviewer_id", user.ID).
			Exists(ctx)
		if err != nil {
			return err
		}

		return auth.Allow(assigned)
	}
}

func WithdrawPaper(paper *Paper) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == paper.SubmittedBy)
	}
}

func AssignReviewers(paper *Paper) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == Editor || user.Role == Chair)
	}
}

func DecidePaper(paper *Paper) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == Editor || user.Role == Chair)
	}
}

func ResubmitPaper(paper *Paper) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == paper.SubmittedBy)
	}
}

func UploadCameraReady(paper *Paper) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == paper.SubmittedBy)
	}
}
