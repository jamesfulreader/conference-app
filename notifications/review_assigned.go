package notifications

import (
	"context"
	"fmt"

	"go.laravel.com/mail"
	"go.laravel.com/notification"

	"app/models"
)

type ReviewAssigned struct {
	Paper   models.Paper
	Review  models.Review
	Track   models.Track
	DueText string
}

func (n ReviewAssigned) Messages(_ context.Context, _ notification.Routes) (notification.Messages, error) {
	due := n.DueText
	if due == "" {
		due = n.Review.DueAt.Format("2006-01-02")
	}

	return notification.Messages{
		Mail: mail.Message{
			Subject: fmt.Sprintf("CCIS: review assignment — %s", n.Paper.Title),
			Text: fmt.Sprintf(
				"You have been assigned to review %q for the International Conference on Green IS.\n\n"+
					"Track: %s\n"+
					"Due: %s\n\n"+
					"Open your CCIS dashboard to accept or decline the assignment and to download the paper. "+
					"To keep reviews blind, please do not try to identify the authors from the submission.",
				n.Paper.Title,
				n.Track.Name,
				due,
			),
		},
	}, nil
}
