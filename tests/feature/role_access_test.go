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

// Wrong-role and cross-user access checks the resource suites don't already
// cover: everything here expects a 403, or a 404 when another user's record
// must not be confirmed to exist.

func TestAuthorCannotOpenTheReviewerDashboard(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })

	client.ActingAs(&author).Get("/dashboard/reviewer").AssertStatus(http.StatusForbidden)
}

func TestAuthorsCannotManageTheSchedule(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	track := client.Create(factories.Track)
	session := client.Create(factories.ProgramSession.For(track, "track"))
	paper := client.Create(factories.Paper.For(track, "track"))

	client.ActingAs(&author).Get("/sessions/create").AssertStatus(http.StatusForbidden)

	client.ActingAs(&author).Post("/sessions", url.Values{
		"track_id":  {itoa(track.ID)},
		"title":     {"Sneaky Session"},
		"starts_at": {"2026-07-01T09:00:00Z"},
		"ends_at":   {"2026-07-01T10:00:00Z"},
	}).AssertStatus(http.StatusForbidden)

	client.ActingAs(&author).Post("/venues", url.Values{
		"name": {"Sneaky Hall"},
	}).AssertStatus(http.StatusForbidden)

	client.ActingAs(&author).Post(
		"/sessions/"+itoa(session.ID)+"/entries",
		url.Values{"paper_id": {itoa(paper.ID)}},
	).AssertStatus(http.StatusForbidden)
}

func TestUsersCannotWithdrawOthersWorkshopEnrollments(t *testing.T) {
	client := tests.New(t)
	workshop := client.Create(factories.Workshop, func(w *models.Workshop) {
		w.Status = models.WorkshopAccepted
	})
	alice := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	bob := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })

	client.ActingAs(&alice).Post(
		"/workshops/"+itoa(workshop.ID)+"/enroll",
		nil,
	).AssertRedirect("/workshops")

	// Bob's own missing enrollment is a 404; Alice's row must survive it.
	client.ActingAs(&bob).Delete(
		"/workshops/" + itoa(workshop.ID) + "/enroll",
	).AssertStatus(http.StatusNotFound)

	count, _ := model.Query[models.WorkshopEnrollment]().
		WhereEq("workshop_id", workshop.ID).
		WhereEq("user_id", alice.ID).
		Count(client.Context())
	if count != 1 {
		t.Errorf("expected Alice's enrollment to survive, got %d", count)
	}
}

func TestGuestsAreRedirectedToLoginFromEveryPage(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{
		"/papers",
		"/papers/create",
		"/reviews",
		"/sessions",
		"/sessions/create",
		"/venues",
		"/workshops/create",
		"/dashboard/author",
	} {
		client.Get(path).AssertRedirect("/login")
	}
}
