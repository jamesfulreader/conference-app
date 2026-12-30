package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAuthorCanProposeAWorkshop(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })

	res := client.ActingAs(&author).Post("/workshops", url.Values{
		"title":       {"Hands-on Carbon Accounting"},
		"description": {"A practical workshop."},
		"capacity":    {"15"},
	})

	res.AssertRedirect("/workshops")

	count, _ := model.Query[models.Workshop]().WhereEq("proposer_id", author.ID).Count(client.Context())
	if count != 1 {
		t.Errorf("expected 1 proposed workshop, got %d", count)
	}
}

func TestNonChairCannotDecideAWorkshop(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	workshop := client.Create(factories.Workshop)

	client.WithoutRedirects().ActingAs(&editor).Post(
		"/workshops/"+itoa(workshop.ID)+"/decide",
		url.Values{"decision": {"accept"}},
	).AssertStatus(http.StatusForbidden)
}

func TestChairCanAcceptAWorkshop(t *testing.T) {
	client := tests.New(t)
	chair := client.Create(factories.User, func(u *models.User) { u.Role = models.Chair })
	workshop := client.Create(factories.Workshop, func(w *models.Workshop) {
		w.Title = "Carbon Accounting"
	})

	client.ActingAs(&chair).Post(
		"/workshops/"+itoa(workshop.ID)+"/decide",
		url.Values{"decision": {"accept"}},
	).AssertRedirect("/workshops")

	updated, err := model.Find[models.Workshop](client.Context(), workshop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.WorkshopAccepted {
		t.Errorf("status = %s, want accepted", updated.Status)
	}
}

func TestEnrolmentRespectsCapacityAndUniqueness(t *testing.T) {
	client := tests.New(t)
	workshop := client.Create(factories.Workshop, func(w *models.Workshop) {
		w.Capacity = 1
		w.Status = models.WorkshopAccepted
	})

	alice := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Author
		u.Name = "Alice"
	})
	bob := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Author
		u.Name = "Bob"
	})

	client.ActingAs(&alice).Post(
		"/workshops/"+itoa(workshop.ID)+"/enroll",
		nil,
	).AssertRedirect("/workshops")

	// Bob is rejected because the workshop is full.
	client.WithoutRedirects().ActingAs(&bob).Post(
		"/workshops/"+itoa(workshop.ID)+"/enroll",
		nil,
	).AssertStatus(http.StatusFound)

	// Alice cannot enrol twice.
	client.WithoutRedirects().ActingAs(&alice).Post(
		"/workshops/"+itoa(workshop.ID)+"/enroll",
		nil,
	).AssertStatus(http.StatusFound)

	count, _ := model.Query[models.WorkshopEnrollment]().
		WhereEq("workshop_id", workshop.ID).
		Count(client.Context())
	if count != 1 {
		t.Errorf("expected 1 enrollment, got %d", count)
	}
}

func TestCannotEnrollInProposedWorkshop(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	workshop := client.Create(factories.Workshop, func(w *models.Workshop) {
		w.Status = models.WorkshopProposed
	})

	client.WithoutRedirects().ActingAs(&author).Post(
		"/workshops/"+itoa(workshop.ID)+"/enroll",
		nil,
	).AssertStatus(http.StatusFound)

	count, _ := model.Query[models.WorkshopEnrollment]().
		WhereEq("workshop_id", workshop.ID).
		Count(client.Context())
	if count != 0 {
		t.Errorf("expected no enrollment, got %d", count)
	}
}

func TestGuestsAreRedirectedFromWorkshops(t *testing.T) {
	client := tests.New(t)

	client.Get("/workshops").AssertRedirect("/login")
}
