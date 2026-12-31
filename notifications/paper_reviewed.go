package notifications

import (
	"context"
	"fmt"

	"go.laravel.com/mail"
	"go.laravel.com/notification"

	"app/models"
)

type PaperReviewed struct {
	Paper models.Paper
}

func (n PaperReviewed) Messages(_ context.Context, _ notification.Routes) (notification.Messages, error) {
	return notification.Messages{
		Mail: mail.Message{
			Subject: fmt.Sprintf("CCIS: reviews in for %s", n.Paper.Title),
			Text: fmt.Sprintf(
				"Both reviews are in for %q. An editor will record a decision soon; you will be notified once it is.\n\n"+
					"You can follow the paper's progress on the CCIS dashboard.",
				n.Paper.Title,
			),
		},
	}, nil
}
