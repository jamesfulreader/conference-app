package jobs

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/notification"

	"app/models"
	"app/notifications"
)

// SendReviewReminders emails reviewers whose review is still outstanding and
// falls due in exactly 7 or 1 days. The scheduler dispatches it once a day
// (see commands.Schedule), so each review gets each reminder exactly once.
type SendReviewReminders struct{}

// DueReminder is one reminder due today: a review reaching a milestone Days
// (7 or 1) calendar days before its due date.
type DueReminder struct {
	Review models.Review
	Days   int
}

func (SendReviewReminders) Handle(ctx context.Context) error {
	reviews, err := model.Query[models.Review]().
		With("reviewer", "paper").
		WhereIn("status", []models.ReviewStatus{models.ReviewAssigned, models.ReviewAccepted}).
		Get(ctx)
	if err != nil {
		return err
	}

	today := date.Of(date.Now(ctx).In(time.UTC))
	for _, reminder := range DueReminders(today, reviews) {
		err := notification.Send(ctx, notifications.ReviewReminder{
			Paper:  *reminder.Review.Paper,
			Review: reminder.Review,
			Days:   reminder.Days,
		}, notification.Routes{
			"mail": mail.Addr(reminder.Review.Reviewer.Email, reminder.Review.Reviewer.Name),
		})
		if err != nil {
			return err
		}
	}

	return nil
}

// DueReminders picks the reviews that reach a reminder milestone today: their
// due date is exactly 7 or 1 calendar days (UTC) away. Reviews that are
// submitted, declined, overdue, or due on any other day are left alone.
func DueReminders(today date.Date, reviews []models.Review) []DueReminder {
	var due []DueReminder
	for _, review := range reviews {
		switch today.DaysUntil(date.Of(review.DueAt.In(time.UTC))) {
		case 7:
			due = append(due, DueReminder{Review: review, Days: 7})
		case 1:
			due = append(due, DueReminder{Review: review, Days: 1})
		}
	}

	return due
}
