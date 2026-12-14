package models

import "time"

type ReviewStatus string

const (
	ReviewAssigned  ReviewStatus = "assigned"
	ReviewAccepted  ReviewStatus = "accepted"
	ReviewDeclined  ReviewStatus = "declined"
	ReviewSubmitted ReviewStatus = "submitted"
)

func (s ReviewStatus) IsActive() bool {
	return s == ReviewAssigned || s == ReviewAccepted || s == ReviewSubmitted
}

type Review struct {
	ID                           int64        `json:"id"`
	PaperID                      int64        `json:"paper_id"`
	ReviewerID                   int64        `json:"reviewer_id"`
	Status                       ReviewStatus `json:"status" db:",default"`
	DueAt                        time.Time    `json:"due_at"`
	OriginalityScore             *int64       `json:"originality_score"`
	TechnicalQualityScore        *int64       `json:"technical_quality_score"`
	RelevanceScore               *int64       `json:"relevance_score"`
	PresentationScore            *int64       `json:"presentation_score"`
	Recommendation               *string      `json:"recommendation"`
	CommentsToAuthor             *string      `json:"comments_to_author"`
	ConfidentialCommentsToEditor *string      `json:"confidential_comments_to_editor"`
	DeclineReason                *string      `json:"decline_reason"`
	SubmittedAt                  *time.Time   `json:"submitted_at"`
	CreatedAt                    time.Time    `json:"created_at"`
	UpdatedAt                    time.Time    `json:"updated_at"`

	Paper    *Paper `json:"paper,omitzero" model:"belongs_to"`
	Reviewer *User  `json:"reviewer,omitzero" model:"belongs_to,foreign_key=reviewer_id"`
}
