package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Remaining validation rules across the forms. Each submission below must fail
// on the named field and leave the database unchanged.

func TestRegistrationValidatesInput(t *testing.T) {
	client := tests.New(t)

	t.Run("password confirmation must match", func(t *testing.T) {
		client.Post("/register", url.Values{
			"name":                  {"Test Author"},
			"email":                 {"mismatch@ccis.test"},
			"password":              {"password"},
			"password_confirmation": {"different"},
		}).AssertInvalid("password")
	})

	t.Run("password must have at least eight characters", func(t *testing.T) {
		client.Post("/register", url.Values{
			"name":                  {"Test Author"},
			"email":                 {"shortpw@ccis.test"},
			"password":              {"short"},
			"password_confirmation": {"short"},
		}).AssertInvalid("password")
	})

	t.Run("email must be unused", func(t *testing.T) {
		client.Create(factories.User, func(u *models.User) { u.Email = "taken@ccis.test" })
		client.Post("/register", url.Values{
			"name":                  {"Test Author"},
			"email":                 {"taken@ccis.test"},
			"password":              {"password"},
			"password_confirmation": {"password"},
		}).AssertInvalid("email")
	})

	// Only the "taken" user exists; failed registrations persist nothing.
	client.AssertDatabaseCount("users", 1)
}

func TestSubmitRequiresAnExistingTrack(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	track := client.Create(factories.Track)

	values := submissionValues(track)
	values.Set("track_id", "999999")

	client.ActingAs(&author).
		Upload("/papers", values, webtest.File{Field: "pdf", Name: "paper.pdf", Content: pdfBytes()}).
		AssertInvalid("track_id")

	client.AssertDatabaseCount("papers", 0)
}

func TestReviewResponseRequiresAValidStatus(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	review := client.Create(factories.Review.For(reviewer, "reviewer"))

	client.ActingAs(&reviewer).
		Post(fmt.Sprintf("/reviews/%d/response", review.ID), responseValues("submitted", "")).
		AssertInvalid("status")

	client.AssertDatabaseHas("reviews", db.Values{"id": review.ID, "status": "assigned"})
}

func TestSessionStoreValidatesInput(t *testing.T) {
	client := tests.New(t)
	chair := client.Create(factories.User, func(u *models.User) { u.Role = models.Chair })
	track := client.Create(factories.Track)

	t.Run("end must be after start", func(t *testing.T) {
		client.ActingAs(&chair).Post("/sessions", url.Values{
			"track_id":  {itoa(track.ID)},
			"title":     {"Backwards"},
			"starts_at": {"2026-07-01T10:00:00Z"},
			"ends_at":   {"2026-07-01T09:00:00Z"},
		}).AssertInvalid("ends_at")
	})

	t.Run("track must exist", func(t *testing.T) {
		client.ActingAs(&chair).Post("/sessions", url.Values{
			"track_id":  {"999999"},
			"title":     {"Ghost Track"},
			"starts_at": {"2026-07-01T09:00:00Z"},
			"ends_at":   {"2026-07-01T10:00:00Z"},
		}).AssertInvalid("track_id")
	})

	client.AssertDatabaseCount("program_sessions", 0)
}

func TestVenueStoreRequiresAName(t *testing.T) {
	client := tests.New(t)
	chair := client.Create(factories.User, func(u *models.User) { u.Role = models.Chair })

	client.ActingAs(&chair).Post("/venues", url.Values{}).AssertInvalid("name")

	client.AssertDatabaseCount("venues", 0)
}

func TestWorkshopProposalValidatesInput(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })

	t.Run("title is required", func(t *testing.T) {
		client.ActingAs(&author).Post("/workshops", url.Values{
			"capacity": {"15"},
		}).AssertInvalid("title")
	})

	t.Run("capacity must be at least one", func(t *testing.T) {
		client.ActingAs(&author).Post("/workshops", url.Values{
			"title":    {"Zero Capacity"},
			"capacity": {"0"},
		}).AssertInvalid("capacity")
	})

	client.AssertDatabaseCount("workshops", 0)
}

func TestWorkshopDecisionRequiresAValidValue(t *testing.T) {
	client := tests.New(t)
	chair := client.Create(factories.User, func(u *models.User) { u.Role = models.Chair })
	workshop := client.Create(factories.Workshop)

	client.ActingAs(&chair).Post(
		"/workshops/"+itoa(workshop.ID)+"/decide",
		url.Values{"decision": {"maybe"}},
	).AssertInvalid("decision")

	client.AssertDatabaseHas("workshops", db.Values{"id": workshop.ID, "status": "proposed"})
}
