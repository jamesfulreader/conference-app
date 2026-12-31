package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type ScheduleEntry struct {
	model.Model

	ID               int64     `json:"id"`
	ProgramSessionID int64     `json:"program_session_id"`
	PaperID          int64     `json:"paper_id"`
	Position         int64     `json:"position" db:",default"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	ProgramSession *ProgramSession `json:"program_session,omitzero" model:"belongs_to,foreign_key=program_session_id"`
	Paper          *Paper          `json:"paper,omitzero" model:"belongs_to"`
}

func ManageSchedule(_ *ScheduleEntry) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == Chair || user.Role == Editor)
	}
}
