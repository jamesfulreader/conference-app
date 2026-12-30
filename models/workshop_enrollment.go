package models

import (
	"time"
)

type WorkshopEnrollment struct {
	ID         int64     `json:"id"`
	WorkshopID int64     `json:"workshop_id"`
	UserID     int64     `json:"user_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Workshop *Workshop `json:"workshop,omitzero" model:"belongs_to"`
	User     *User     `json:"user,omitzero" model:"belongs_to"`
}
