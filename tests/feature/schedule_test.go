package feature_test

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func TestChairCanCreateVenueAndSessionAndAssignPaper(t *testing.T) {
	client := tests.New(t)
	chair := client.Create(factories.User, func(u *models.User) { u.Role = models.Chair })

	res := client.ActingAs(&chair).Get("/venues")
	res.AssertOK().AssertInertia("Venues/Index")

	start := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)
	end := time.Now().Add(25 * time.Hour).UTC().Format(time.RFC3339)

	venue := client.Create(factories.Venue, func(v *models.Venue) { v.Name = "Main Hall" })
	track := client.Create(factories.Track)
	paper := client.Create(factories.Paper.For(track, "track"), func(p *models.Paper) {
		p.Status = models.StatusAccepted
		p.Title = "Accepted Talk"
	})
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	client.Create(factories.PaperAuthor.For(paper, "paper"), func(a *models.PaperAuthor) {
		a.Name = author.Name
		a.Email = author.Email
		a.IsCorresponding = true
	})

	_ = venue

	// Create a session through the API
	client.ActingAs(&chair).Post("/sessions", url.Values{
		"track_id":  {"1"},
		"venue_id":  {"1"},
		"title":     {"Keynote"},
		"starts_at": {start},
		"ends_at":   {end},
	}).AssertRedirect("/sessions")

	// Find the session we just created
	session, err := model.Find[models.ProgramSession](client.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}

	// Assign the paper to the session
	client.ActingAs(&chair).Post(
		"/sessions/"+itoa(session.ID)+"/entries",
		url.Values{"paper_id": {itoa(paper.ID)}},
	).AssertRedirect("/sessions/" + itoa(session.ID) + "/entries")

	entries, err := model.Query[models.ScheduleEntry]().
		WhereEq("program_session_id", session.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 schedule entry, got %d", len(entries))
	}
	if entries[0].PaperID != paper.ID {
		t.Errorf("entry paper = %d, want %d", entries[0].PaperID, paper.ID)
	}

	// Printable programme page renders for the chair
	client.ActingAs(&chair).Get("/program").AssertOK().
		AssertInertia("Program/Show")
}

func TestCannotScheduleANonAcceptedPaper(t *testing.T) {
	client := tests.New(t)
	chair := client.Create(factories.User, func(u *models.User) { u.Role = models.Chair })
	track := client.Create(factories.Track)
	session := client.Create(factories.ProgramSession.For(track, "track"))
	submitted := client.Create(factories.Paper.For(track, "track"), func(p *models.Paper) {
		p.Status = models.StatusSubmitted
	})

	client.WithoutRedirects().ActingAs(&chair).Post(
		"/sessions/"+itoa(session.ID)+"/entries",
		url.Values{"paper_id": {itoa(submitted.ID)}},
	).AssertStatus(http.StatusFound)

	count, _ := model.Query[models.ScheduleEntry]().
		WhereEq("program_session_id", session.ID).
		Count(client.Context())
	if count != 0 {
		t.Errorf("expected no entries, got %d", count)
	}
}

func TestAuthorCannotManageVenues(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })

	client.ActingAs(&author).Get("/venues/create").AssertStatus(http.StatusForbidden)
}

func TestGuestsAreRedirectedFromProgramme(t *testing.T) {
	client := tests.New(t)

	client.Get("/program").AssertRedirect("/login")
}
