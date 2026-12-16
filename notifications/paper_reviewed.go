package notifications

import (
	"fmt"

	"go.laravel.com/mail"
	"go.laravel.com/notification"

	"app/models"
)

type PaperReviewed struct {
	Paper models.Paper
}

func (n PaperReviewed) Messages(_ notification.Routes) (notification.Messages, error) {
	return notification.Messages{
		Mail: mail.Message{
			Subject: fmt.Sprintf("CCIS: reviews complete — %s", n.Paper.Title),
			Text: fmt.Sprintf(
				"Both reviews for %q are in. The paper is now ready for a decision — open the CCIS dashboard to record it.",
				n.Paper.Title,
			),
		},
	}, nil
}
