package models

import (
	"context"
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
