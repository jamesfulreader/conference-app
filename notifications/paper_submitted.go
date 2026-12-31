package notifications

import (
	"context"
	"fmt"

	"go.laravel.com/mail"
	"go.laravel.com/notification"

	"app/models"
)

type PaperSubmitted struct {
	Paper models.Paper
}

func (n PaperSubmitted) Messages(_ context.Context, _ notification.Routes) (notification.Messages, error) {
	return notification.Messages{
		Mail: mail.Message{
			Subject: fmt.Sprintf("CCIS: paper submitted — %s", n.Paper.Title),
			Text: fmt.Sprintf(
				"Your paper %q was submitted to the International Conference on Green IS.\n\n"+
					"You can follow its progress on the CCIS dashboard. You will hear from us again once the review process starts.",
				n.Paper.Title,
			),
		},
	}, nil
}
