package models

import (
	"time"

	"go.laravel.com/model"
)

type ReviewerTrack struct {
	model.Model

	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	TrackID   int64     `json:"track_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User  *User  `json:"user,omitzero" model:"belongs_to"`
	Track *Track `json:"track,omitzero" model:"belongs_to"`
}
