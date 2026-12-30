package feature_test

import (
	"net/http"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestChairCanViewReports(t *testing.T) {
	client := tests.New(t)
	chair := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Chair
		u.Name = "Reports Chair"
	})

	track := client.Create(factories.Track)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	reviewerA := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Reviewer
		u.Name = "Reviewer Alpha"
	})
	reviewerB := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Reviewer
		u.Name = "Reviewer Beta"
	})

	accepted := client.Create(factories.Paper.For("user", author).For("track", track), func(p *models.Paper) {
		p.Status = models.StatusAccepted
	})
	rejected := client.Create(factories.Paper.For("user", author).For("track", track), func(p *models.Paper) {
		p.Status = models.StatusRejected
	})
	pending := client.Create(factories.Paper.For("user", author).For("track", track))

	due := time.Now().Add(7 * 24 * time.Hour)
	client.Create(factories.Review.For("paper", accepted).For("reviewer", reviewerA), func(r *models.Review) {
		r.Status = models.ReviewAccepted
		r.DueAt = due
	})
	client.Create(factories.Review.For("paper", accepted).For("reviewer", reviewerB), func(r *models.Review) {
		r.Status = models.ReviewSubmitted
		r.DueAt = due
		r.SubmittedAt = &due
	})
	client.Create(factories.Review.For("paper", rejected).For("reviewer", reviewerA), func(r *models.Review) {
		r.Status = models.ReviewAccepted
		r.DueAt = due
	})
	client.Create(factories.Review.For("paper", pending).For("reviewer", reviewerB), func(r *models.Review) {
		r.Status = models.ReviewAssigned
		r.DueAt = due
	})

	res := client.ActingAs(&chair).Get("/reports")

	res.AssertOK().
		AssertInertia("Reports/Show").
		AssertProp("summary.total_papers", 3.0).
		AssertProp("summary.decided_papers", 2.0).
		AssertProp("summary.accept_rate", 0.5)

	_ = accepted
	_ = rejected
	_ = pending
}

func TestEditorCanViewReports(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })

	client.ActingAs(&editor).Get("/reports").AssertOK()
}

func TestAuthorCannotViewReports(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })

	client.ActingAs(&author).Get("/reports").AssertStatus(http.StatusForbidden)
}

func TestGuestsAreRedirectedFromReports(t *testing.T) {
	client := tests.New(t)

	client.Get("/reports").AssertRedirect("/login")
}
