package models

import (
	"time"

	"go.laravel.com/model"
)

type Track struct {
	model.Model

	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
