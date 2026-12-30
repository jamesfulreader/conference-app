package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/mail"
	"go.laravel.com/notification"
	"go.laravel.com/notificationtest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/notifications"
	"app/tests"
)

func TestDueRemindersPickReviewsSevenAndOneDayOut(t *testing.T) {
	// Fixed today: 2026-03-02 (UTC).
	today, err := date.Parse("2026-03-02")
	if err != nil {
		t.Fatal(err)
	}

	reviews := []models.Review{
		{ID: 1, DueAt: time.Date(2026, 3, 9, 12, 0, 0, 0, time.UTC)},                     // 7 days out
		{ID: 2, DueAt: time.Date(2026, 3, 9, 0, 1, 0, 0, time.UTC)},                      // 7 days out, just after midnight
		{ID: 3, DueAt: time.Date(2026, 3, 3, 23, 59, 0, 0, time.UTC)},                    // 1 day out, late in the day
		{ID: 4, DueAt: time.Date(2026, 3, 3, 7, 0, 0, 0, time.UTC)},                      // 1 day out, early
		{ID: 5, DueAt: time.Date(2026, 3, 6, 12, 0, 0, 0, time.UTC)},                     // 4 days out
		{ID: 6, DueAt: time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)},                     // due today
		{ID: 7, DueAt: time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)},                     // overdue
		{ID: 8, DueAt: time.Date(2026, 3, 16, 12, 0, 0, 0, time.UTC)},                    // 14 days out
		{ID: 9, DueAt: time.Date(2026, 3, 9, 1, 0, 0, 0, time.FixedZone("UTC+2", 7200))}, // 7 days locally, 6 in UTC
	}

	want := map[int64]int{1: 7, 2: 7, 3: 1, 4: 1}

	due := jobs.DueReminders(today, reviews)

	if len(due) != len(want) {
		t.Fatalf("DueReminders returned %d reminders, want %d: %+v", len(due), len(want), due)
	}

	for _, reminder := range due {
		days, ok := want[reminder.Review.ID]
		if !ok {
			t.Errorf("review %d unexpectedly picked (days = %d)", reminder.Review.ID, reminder.Days)
			continue
		}
		if reminder.Days != days {
			t.Errorf("review %d reminder days = %d, want %d", reminder.Review.ID, reminder.Days, days)
		}
	}
}

func TestReviewReminderJobEmailsReviewersWithOutstandingReviews(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)

	// Fixed today: 2026-03-02 09:00 UTC — the time the scheduler runs the job.
	client.TravelTo(time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC))

	author := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Author
		u.Name = "Ada Author"
		u.Email = "ada.author@ccis.test"
	})
	paper := client.Create(factories.Paper.For("user", author), func(p *models.Paper) {
		p.Title = "Solar Data Centres"
		p.Status = models.StatusUnderReview
	})

	weekOut := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Reviewer
		u.Name = "Rita Week"
		u.Email = "rita.week@ccis.test"
	})
	dayOut := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Reviewer
		u.Name = "Dan Day"
		u.Email = "dan.day@ccis.test"
	})
	farOut := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Reviewer
		u.Name = "Fiona Far"
		u.Email = "fiona.far@ccis.test"
	})
	submitted := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Reviewer
		u.Name = "Sam Submitted"
		u.Email = "sam.submitted@ccis.test"
	})
	declined := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Reviewer
		u.Name = "Dee Declined"
		u.Email = "dee.declined@ccis.test"
	})

	client.Create(factories.Review.For("paper", paper).For("reviewer", weekOut), func(r *models.Review) {
		r.Status = models.ReviewAssigned
		r.DueAt = time.Date(2026, 3, 9, 17, 0, 0, 0, time.UTC) // 7 days out
	})
	client.Create(factories.Review.For("paper", paper).For("reviewer", dayOut), func(r *models.Review) {
		r.Status = models.ReviewAccepted
		r.DueAt = time.Date(2026, 3, 3, 17, 0, 0, 0, time.UTC) // 1 day out
	})
	client.Create(factories.Review.For("paper", paper).For("reviewer", farOut), func(r *models.Review) {
		r.Status = models.ReviewAssigned
		r.DueAt = time.Date(2026, 3, 6, 17, 0, 0, 0, time.UTC) // 4 days out
	})
	client.Create(factories.Review.For("paper", paper).For("reviewer", submitted), func(r *models.Review) {
		r.Status = models.ReviewSubmitted
		r.DueAt = time.Date(2026, 3, 3, 17, 0, 0, 0, time.UTC) // due tomorrow but already submitted
	})
	client.Create(factories.Review.For("paper", paper).For("reviewer", declined), func(r *models.Review) {
		r.Status = models.ReviewDeclined
		r.DueAt = time.Date(2026, 3, 3, 17, 0, 0, 0, time.UTC) // due tomorrow but declined
	})

	client.Attempt(jobs.SendReviewReminders{}).AssertSucceeded()

	sent.AssertSentTimes[notifications.ReviewReminder](2)

	sent.AssertSent(func(s notificationtest.Sent[notifications.ReviewReminder]) bool {
		return s.Mail != nil &&
			s.Notification.Days == 7 &&
			s.Mail.HasTo(weekOut.Email) &&
			strings.Contains(s.Mail.Subject, "due in one week") &&
			strings.Contains(s.Mail.Subject, "Solar Data Centres") &&
			!strings.Contains(s.Mail.Text, author.Name) &&
			!strings.Contains(s.Mail.Text, author.Email)
	})

	sent.AssertSent(func(s notificationtest.Sent[notifications.ReviewReminder]) bool {
		return s.Mail != nil &&
			s.Notification.Days == 1 &&
			s.Mail.HasTo(dayOut.Email) &&
			strings.Contains(s.Mail.Subject, "due tomorrow") &&
			strings.Contains(s.Mail.Subject, "Solar Data Centres") &&
			!strings.Contains(s.Mail.Text, author.Name) &&
			!strings.Contains(s.Mail.Text, author.Email)
	})

	for _, reviewer := range []models.User{farOut, submitted, declined} {
		sent.AssertNotSentTo[notifications.ReviewReminder](notification.Routes{
			"mail": mail.Addr(reviewer.Email, reviewer.Name),
		})
	}
}
