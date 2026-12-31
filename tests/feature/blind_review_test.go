package feature_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/notificationtest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/notifications"
	"app/tests"
)

// Blind review (spec rule 5): everything a reviewer can see — pages, props and
// emails — must stay free of author names, emails and affiliations, and the
// author-facing paper page is not part of the reviewer surface at all.

func TestAssignedReviewerCannotOpenThePaperPage(t *testing.T) {
	client, reviewer, paper := blindReviewFixture(t)

	client.ActingAs(&reviewer).
		Get(fmt.Sprintf("/papers/%d", paper.ID)).
		AssertStatus(http.StatusForbidden)
}

func TestUnassignedReviewerCannotDownloadThePDF(t *testing.T) {
	client, _, paper := blindReviewFixture(t)
	other := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })

	client.ActingAs(&other).
		Get(fmt.Sprintf("/papers/%d/file", paper.ID)).
		AssertStatus(http.StatusForbidden)
}

func TestAssignmentEmailHidesAuthorIdentity(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	affiliation := "Secret University"
	owner := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Author
		u.Name = "Zed Authorson"
		u.Email = "zed.authorson@secret.test"
		u.Affiliation = &affiliation
	})
	paper := client.Create(factories.Paper.For(owner, "user"), func(p *models.Paper) {
		p.Title = "Blind Assignment Paper"
	})
	reviewerA := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	reviewerB := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(reviewerA.ID, reviewerB.ID)).
		AssertRedirect(fmt.Sprintf("/papers/%d", paper.ID))

	sent.AssertSentTimes[notifications.ReviewAssigned](2)

	for _, reviewer := range []models.User{reviewerA, reviewerB} {
		sent.AssertSent(func(s notificationtest.Sent[notifications.ReviewAssigned]) bool {
			return s.Mail != nil &&
				s.Mail.HasTo(reviewer.Email) &&
				strings.Contains(s.Mail.Subject, "Blind Assignment Paper") &&
				!strings.Contains(s.Mail.Text, owner.Name) &&
				!strings.Contains(s.Mail.Text, owner.Email) &&
				!strings.Contains(s.Mail.Text, *owner.Affiliation)
		})
	}
}

func TestReminderEmailHidesAuthorIdentity(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)

	// Fixed today: 2026-03-02 09:00 UTC — the time the scheduler runs the job.
	client.TravelTo(time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC))

	affiliation := "Secret University"
	author := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Author
		u.Name = "Zed Authorson"
		u.Email = "zed.authorson@secret.test"
		u.Affiliation = &affiliation
	})
	paper := client.Create(factories.Paper.For(author, "user"), func(p *models.Paper) {
		p.Title = "Blind Reminder Paper"
		p.Status = models.StatusUnderReview
	})
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	client.Create(factories.Review.For(paper, "paper").For(reviewer, "reviewer"), func(r *models.Review) {
		r.Status = models.ReviewAssigned
		r.DueAt = time.Date(2026, 3, 9, 17, 0, 0, 0, time.UTC) // 7 days out
	})

	client.Attempt(jobs.SendReviewReminders{}).AssertSucceeded()

	sent.AssertSentTimes[notifications.ReviewReminder](1)

	sent.AssertSent(func(s notificationtest.Sent[notifications.ReviewReminder]) bool {
		return s.Mail != nil &&
			s.Mail.HasTo(reviewer.Email) &&
			strings.Contains(s.Mail.Subject, "Blind Reminder Paper") &&
			!strings.Contains(s.Mail.Text, author.Name) &&
			!strings.Contains(s.Mail.Text, author.Email) &&
			!strings.Contains(s.Mail.Text, *author.Affiliation)
	})
}
