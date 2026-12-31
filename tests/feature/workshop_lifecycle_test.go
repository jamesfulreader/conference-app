package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Happy-path gaps in the workshop life cycle: rejecting a proposal and
// withdrawing from an enrolment.

func TestChairCanRejectAWorkshop(t *testing.T) {
	client := tests.New(t)
	chair := client.Create(factories.User, func(u *models.User) { u.Role = models.Chair })
	workshop := client.Create(factories.Workshop)

	client.ActingAs(&chair).Post(
		"/workshops/"+itoa(workshop.ID)+"/decide",
		url.Values{"decision": {"reject"}},
	).AssertRedirect("/workshops")

	updated, err := model.Find[models.Workshop](client.Context(), workshop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.WorkshopRejected {
		t.Errorf("status = %s, want rejected", updated.Status)
	}
}

func TestAuthorCanWithdrawTheirWorkshopEnrollment(t *testing.T) {
	client := tests.New(t)
	workshop := client.Create(factories.Workshop, func(w *models.Workshop) {
		w.Status = models.WorkshopAccepted
	})
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })

	client.ActingAs(&author).Post(
		"/workshops/"+itoa(workshop.ID)+"/enroll",
		nil,
	).AssertRedirect("/workshops")

	client.ActingAs(&author).Delete(
		"/workshops/" + itoa(workshop.ID) + "/enroll",
	).AssertRedirect("/workshops")

	count, _ := model.Query[models.WorkshopEnrollment]().
		WhereEq("workshop_id", workshop.ID).
		Count(client.Context())
	if count != 0 {
		t.Errorf("expected no enrollments after withdraw, got %d", count)
	}
}
