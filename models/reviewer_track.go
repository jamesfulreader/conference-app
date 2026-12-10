package models

import "time"

type ReviewerTrack struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	TrackID   int64     `json:"track_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User  *User  `json:"user,omitzero" model:"belongs_to"`
	Track *Track `json:"track,omitzero" model:"belongs_to"`
}
