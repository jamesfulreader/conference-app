package models

import (
	"time"

	"go.laravel.com/model"
)

type Settings struct {
	model.Model

	ID                 int64      `json:"id"`
	SubmissionDeadline *time.Time `json:"submission_deadline"`
	ReviewWindowDays   int64      `json:"review_window_days" db:",default"`
	MaxPDFMB           int64      `json:"max_pdf_mb" db:"max_pdf_mb,default"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}
