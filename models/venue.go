package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Venue struct {
	model.Model

	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Capacity  *int64    `json:"capacity"`
	Notes     *string   `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	ProgramSessions []ProgramSession `json:"program_sessions,omitzero" model:"has_many"`
}

func ManageVenues(_ *Venue) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == Chair || user.Role == Editor)
	}
}
