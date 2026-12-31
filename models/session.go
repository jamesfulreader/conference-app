package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// ProgramSession is a slot in the conference programme (a paper session).
// The DB table is `program_sessions` because `sessions` is reserved for
// the framework's HTTP session storage.
type ProgramSession struct {
	model.Model

	ID        int64     `json:"id"`
	TrackID   int64     `json:"track_id"`
	VenueID   *int64    `json:"venue_id"`
	Title     string    `json:"title"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Track           *Track          `json:"track,omitzero" model:"belongs_to"`
	Venue           *Venue          `json:"venue,omitzero" model:"belongs_to"`
	ScheduleEntries []ScheduleEntry `json:"schedule_entries,omitzero" model:"has_many"`
}

func ManageProgramSessions(_ *ProgramSession) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == Chair || user.Role == Editor)
	}
}
