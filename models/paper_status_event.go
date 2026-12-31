package models

import (
	"time"

	"go.laravel.com/model"
)

type PaperStatusEvent struct {
	model.Model

	ID         int64        `json:"id"`
	PaperID    int64        `json:"paper_id"`
	ActorID    *int64       `json:"actor_id"`
	FromStatus *PaperStatus `json:"from_status"`
	ToStatus   PaperStatus  `json:"to_status"`
	Note       *string      `json:"note"`
	CreatedAt  time.Time    `json:"created_at"`

	Actor *User  `json:"actor,omitzero" model:"belongs_to,foreign_key=actor_id"`
	Paper *Paper `json:"paper,omitzero" model:"belongs_to"`
}
