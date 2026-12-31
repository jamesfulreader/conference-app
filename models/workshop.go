package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type WorkshopStatus string

const (
	WorkshopProposed WorkshopStatus = "proposed"
	WorkshopAccepted WorkshopStatus = "accepted"
	WorkshopRejected WorkshopStatus = "rejected"
)

type Workshop struct {
	model.Model

	ID          int64          `json:"id"`
	ProposerID  int64          `json:"proposer_id"`
	Title       string         `json:"title"`
	Description *string        `json:"description"`
	Capacity    int64          `json:"capacity" db:",default"`
	Status      WorkshopStatus `json:"status" db:",default"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`

	Proposer        *User                `json:"proposer,omitzero" model:"belongs_to,foreign_key=proposer_id"`
	Enrollments     []WorkshopEnrollment `json:"enrollments,omitzero" model:"has_many"`
	EnrollmentCount int64                `json:"enrollment_count" db:"-"`
}

// ProposeWorkshop allows any logged-in user to propose a workshop.
func ProposeWorkshop(_ *Workshop) auth.Ability[User] {
	return func(_ context.Context, _ *User) error {
		return auth.Allow(true)
	}
}

// DecideWorkshop is restricted to chairs.
func DecideWorkshop(_ *Workshop) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == Chair)
	}
}

// EnrollInWorkshop is open to any logged-in user (checked in the handler too).
func EnrollInWorkshop(_ *Workshop) auth.Ability[User] {
	return func(_ context.Context, _ *User) error {
		return auth.Allow(true)
	}
}
