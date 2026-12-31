package notifications

import (
	"context"
	"fmt"

	"go.laravel.com/mail"
	"go.laravel.com/notification"

	"app/models"
)

// ReviewReminder nudges a reviewer about an outstanding review that is due in
// 7 or 1 days (Days). Like every reviewer-facing message it carries no author
// identities — blind review applies to reminders too.
type ReviewReminder struct {
	Paper  models.Paper
	Review models.Review
	Days   int
}

func (n ReviewReminder) Messages(_ context.Context, _ notification.Routes) (notification.Messages, error) {
	due := "due tomorrow"
	if n.Days == 7 {
		due = "due in one week"
	}

	return notification.Messages{
		Mail: mail.Message{
			Subject: fmt.Sprintf("CCIS: review %s — %s", due, n.Paper.Title),
			Text: fmt.Sprintf(
				"Reminder: your review of %q for the International Conference on Green IS is %s (%s).\n\n"+
					"Open your CCIS dashboard to accept or decline the assignment and to submit your review.",
				n.Paper.Title,
				due,
				n.Review.DueAt.Format("2006-01-02"),
			),
		},
	}, nil
}
