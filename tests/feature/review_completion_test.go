package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"

	"app/database/factories"
	"app/models"
	"app/notifications"
	"app/tests"
)

func TestSecondReviewSubmissionMarksThePaperReviewedAndNotifiesEditors(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	editor := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Editor
		u.Email = "ed.editor@ccis.test"
	})
	chair := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Chair
		u.Email = "cara.chair@ccis.test"
	})
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For(author, "user"), func(p *models.Paper) {
		p.Title = "Both Reviews Done"
		p.Status = models.StatusUnderReview
	})
	reviewerA := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	reviewerB := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	reviewA := client.Create(factories.Review.For(paper, "paper").For(reviewerA, "reviewer"), func(r *models.Review) {
		r.Status = models.ReviewAccepted
	})
	reviewB := client.Create(factories.Review.For(paper, "paper").For(reviewerB, "reviewer"), func(r *models.Review) {
		r.Status = models.ReviewAccepted
	})

	client.ActingAs(&reviewerA).
		Patch(fmt.Sprintf("/reviews/%d", reviewA.ID), reviewFormValues()).
		AssertRedirect(fmt.Sprintf("/reviews/%d", reviewA.ID))

	client.AssertDatabaseHas("papers", db.Values{"id": paper.ID, "status": "under_review"})
	sent.AssertNotSent[notifications.PaperReviewed]()

	client.ActingAs(&reviewerB).
		Patch(fmt.Sprintf("/reviews/%d", reviewB.ID), reviewFormValues()).
		AssertRedirect(fmt.Sprintf("/reviews/%d", reviewB.ID))

	client.AssertDatabaseHas("papers", db.Values{"id": paper.ID, "status": "reviewed"})
	sent.AssertSentTimes[notifications.PaperReviewed](2)
	sent.AssertSent(func(s notificationtest.Sent[notifications.PaperReviewed]) bool {
		return s.Mail != nil &&
			s.Mail.HasTo(editor.Email) &&
			strings.Contains(s.Mail.Subject, "Both Reviews Done")
	})
	sent.AssertSent(func(s notificationtest.Sent[notifications.PaperReviewed]) bool {
		return s.Mail != nil && s.Mail.HasTo(chair.Email)
	})
	sent.AssertNotSentTo[notifications.PaperReviewed](&author)
}

func TestReplacementReviewSubmissionMarksThePaperReviewed(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	editor := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Editor
		u.Email = "ed.editor@ccis.test"
	})
	paper := client.Create(factories.Paper, func(p *models.Paper) {
		p.Status = models.StatusUnderReview
	})
	submitter := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	decliner := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	replacement := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	client.Create(factories.Review.For(paper, "paper").For(submitter, "reviewer"), func(r *models.Review) {
		r.Status = models.ReviewSubmitted
	})
	client.Create(factories.Review.For(paper, "paper").For(decliner, "reviewer"), func(r *models.Review) {
		r.Status = models.ReviewDeclined
	})
	fresh := client.Create(factories.Review.For(paper, "paper").For(replacement, "reviewer"), func(r *models.Review) {
		r.Status = models.ReviewAccepted
	})

	client.ActingAs(&replacement).
		Patch(fmt.Sprintf("/reviews/%d", fresh.ID), reviewFormValues()).
		AssertRedirect(fmt.Sprintf("/reviews/%d", fresh.ID))

	client.AssertDatabaseHas("papers", db.Values{"id": paper.ID, "status": "reviewed"})
	sent.AssertSent(func(s notificationtest.Sent[notifications.PaperReviewed]) bool {
		return s.Mail != nil && s.Mail.HasTo(editor.Email)
	})

	paper, err := model.Find[models.Paper](client.Context(), paper.ID)
	if err != nil {
		t.Fatal(err)
	}

	if paper.Status != models.StatusReviewed {
		t.Errorf("paper status = %s, want reviewed", paper.Status)
	}
}
