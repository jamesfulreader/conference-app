package notifications

import (
	"fmt"

	"go.laravel.com/mail"
	"go.laravel.com/notification"

	"app/models"
)

type ReviewAssigned struct {
	Paper  models.Paper
	Review models.Review
}

func (n ReviewAssigned) Messages(_ notification.Routes) (notification.Messages, error) {
	return notification.Messages{
		Mail: mail.Message{
			Subject: fmt.Sprintf("CCIS: review assigned — %s", n.Paper.Title),
			Text: fmt.Sprintf(
				"You have been assigned to review a submission for the International Conference on Green IS.\n\n"+
					"Paper: %s\n\n"+
					"Please accept or decline the assignment from your CCIS dashboard. Your review is due %s.",
				n.Paper.Title,
				n.Review.DueAt.Format("2006-01-02"),
			),
		},
	}, nil
}
