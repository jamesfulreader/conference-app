package models

import (
	"time"

	"go.laravel.com/model"
)

type PaperAuthor struct {
	model.Model

	ID              int64     `json:"id"`
	PaperID         int64     `json:"paper_id"`
	Name            string    `json:"name"`
	Email           string    `json:"email"`
	Affiliation     *string   `json:"affiliation"`
	IsCorresponding bool      `json:"is_corresponding" db:",default"`
	Position        int64     `json:"position" db:",default"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Paper *Paper `json:"paper,omitzero" model:"belongs_to"`
}
