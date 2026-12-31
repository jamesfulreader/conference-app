package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/notifications"
	"app/tests"
)

func assignValues(reviewerIDs ...int64) url.Values {
	values := url.Values{}
	for i, id := range reviewerIDs {
		values.Set(fmt.Sprintf("reviewer_ids[%d]", i), strconv.FormatInt(id, 10))
	}
	return values
}

func TestEditorCanAssignTwoReviewers(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	owner := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For(owner, "user"), func(p *models.Paper) {
		p.Title = "Greener Data Centres"
	})
	reviewerA := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	reviewerB := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	client.Create(factories.Settings, func(s *models.Settings) { s.ReviewWindowDays = 10 })

	client.FreezeSecond()
	now := client.Now()

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(reviewerA.ID, reviewerB.ID)).
		AssertRedirect(fmt.Sprintf("/papers/%d", paper.ID)).
		AssertFlash("status", "Reviewers assigned. Both reviewers have been notified.")

	wantDue := now.AddDate(0, 0, 10)
	for _, reviewer := range []models.User{reviewerA, reviewerB} {
		review, err := model.Query[models.Review]().
			WhereEq("paper_id", paper.ID).
			WhereEq("reviewer_id", reviewer.ID).
			First(client.Context())
		if err != nil {
			t.Fatal(err)
		}

		if review.Status != models.ReviewAssigned {
			t.Errorf("review status = %s, want assigned", review.Status)
		}

		if review.DueAt.Unix() != wantDue.Unix() {
			t.Errorf("review due_at = %s, want %s", review.DueAt, wantDue)
		}

		sent.AssertSent(func(s notificationtest.Sent[notifications.ReviewAssigned]) bool {
			return s.Mail != nil &&
				s.Mail.HasTo(reviewer.Email) &&
				strings.Contains(s.Mail.Subject, "Greener Data Centres") &&
				strings.Contains(s.Mail.Text, "Greener Data Centres") &&
				!strings.Contains(s.Mail.Text, owner.Name) &&
				!strings.Contains(s.Mail.Text, owner.Email)
		})
	}

	client.AssertDatabaseHas("papers", db.Values{"id": paper.ID, "status": "under_review"})
}

func TestAssignRequiresExactlyTwoDistinctReviewers(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	paper := client.Create(factories.Paper)
	reviewerA := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	reviewerB := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })

	t.Run("one reviewer", func(t *testing.T) {
		client.ActingAs(&editor).
			Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(reviewerA.ID)).
			AssertInvalid("reviewer_ids")
	})

	t.Run("three reviewers", func(t *testing.T) {
		reviewerC := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
		client.ActingAs(&editor).
			Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(reviewerA.ID, reviewerB.ID, reviewerC.ID)).
			AssertInvalid("reviewer_ids")
	})

	t.Run("the same reviewer twice", func(t *testing.T) {
		client.ActingAs(&editor).
			Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(reviewerA.ID, reviewerA.ID)).
			AssertInvalid("reviewer_ids")
	})

	client.AssertDatabaseCount("reviews", 0)
}

func TestCannotAssignAReviewerWithAFullLoad(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	paper := client.Create(factories.Paper)
	busy := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	client.CreateMany(4, factories.Review.For(busy, "reviewer"))
	reviewerB := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(busy.ID, reviewerB.ID)).
		AssertInvalid("reviewer_ids")

	client.AssertDatabaseCount("reviews", 4)
}

func TestCannotAssignAConflictOfInterestReviewer(t *testing.T) {
	t.Run("the submitting author", func(t *testing.T) {
		client := tests.New(t)
		editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
		owner := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
		paper := client.Create(factories.Paper.For(owner, "user"))
		reviewerB := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })

		client.ActingAs(&editor).
			Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(owner.ID, reviewerB.ID)).
			AssertInvalid("reviewer_ids")

		client.AssertDatabaseCount("reviews", 0)
	})

	t.Run("a co-author", func(t *testing.T) {
		client := tests.New(t)
		editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
		paper := client.Create(factories.Paper)
		coauthor := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
		client.Create(factories.PaperAuthor.For(paper, "paper"), func(a *models.PaperAuthor) {
			a.Email = coauthor.Email
		})
		reviewerB := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })

		client.ActingAs(&editor).
			Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(coauthor.ID, reviewerB.ID)).
			AssertInvalid("reviewer_ids")

		client.AssertDatabaseCount("reviews", 0)
	})
}

func TestCannotAssignANonReviewer(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	paper := client.Create(factories.Paper)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	reviewerB := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(author.ID, reviewerB.ID)).
		AssertInvalid("reviewer_ids")

	client.AssertDatabaseCount("reviews", 0)
}

func TestCannotAssignReviewersToAFullPaper(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	paper := client.Create(factories.Paper)
	client.CreateMany(2, factories.Review.For(paper, "paper"))
	reviewerA := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	reviewerB := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(reviewerA.ID, reviewerB.ID)).
		AssertInvalid("paper")

	client.AssertDatabaseCount("reviews", 2)
}

func TestCannotAssignReviewersToAClosedPaper(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	paper := client.Create(factories.Paper.State(factories.Withdrawn))
	reviewerA := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	reviewerB := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(reviewerA.ID, reviewerB.ID)).
		AssertInvalid("paper")

	client.AssertDatabaseCount("reviews", 0)
}

func TestOnlyEditorsCanAssignReviewers(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper)
	reviewerA := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	reviewerB := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })

	client.Get(fmt.Sprintf("/papers/%d/reviews/create", paper.ID)).AssertRedirect("/login")

	client.ActingAs(&author).
		Get(fmt.Sprintf("/papers/%d/reviews/create", paper.ID)).
		AssertStatus(http.StatusForbidden)
	client.ActingAs(&author).
		Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(reviewerA.ID, reviewerB.ID)).
		AssertStatus(http.StatusForbidden)

	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	client.ActingAs(&reviewer).
		Get(fmt.Sprintf("/papers/%d/reviews/create", paper.ID)).
		AssertStatus(http.StatusForbidden)

	chair := client.Create(factories.User, func(u *models.User) { u.Role = models.Chair })
	client.ActingAs(&chair).
		Get(fmt.Sprintf("/papers/%d/reviews/create", paper.ID)).
		AssertInertia("Reviews/Create")

	client.AssertDatabaseCount("reviews", 0)
}

func TestAssignScreenShowsReviewerLoadAndTracks(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	track := client.Create(factories.Track)
	paper := client.Create(factories.Paper.For(track, "track"))
	reviewer := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Reviewer
		u.Name = "Pat Reviewer"
	})
	client.Create(factories.ReviewerTrack.For(reviewer, "user").For(track, "track"))
	client.CreateMany(2, factories.Review.For(reviewer, "reviewer"))

	res := client.ActingAs(&editor).
		Get(fmt.Sprintf("/papers/%d/reviews/create", paper.ID)).
		AssertInertia("Reviews/Create")

	type candidateView struct {
		ID            int64    `json:"id"`
		Name          string   `json:"name"`
		Tracks        []string `json:"tracks"`
		ActiveReviews int64    `json:"active_reviews"`
		TrackMatch    bool     `json:"track_match"`
	}

	candidates := res.Prop[[]candidateView]("reviewers")
	found := false
	for _, c := range candidates {
		if c.ID != reviewer.ID {
			continue
		}

		found = true
		if c.Name != "Pat Reviewer" || c.ActiveReviews != 2 {
			t.Errorf("candidate = %+v, want Pat Reviewer with 2 active reviews", c)
		}

		if len(c.Tracks) != 1 || c.Tracks[0] != track.Name || !c.TrackMatch {
			t.Errorf("candidate tracks = %+v, want [%s] with track match", c.Tracks, track.Name)
		}
	}

	if !found {
		t.Errorf("candidates = %+v, want reviewer %d", candidates, reviewer.ID)
	}
}

type reviewPaperView struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	TrackName string `json:"track_name"`
}

type reviewRowView struct {
	ID    int64           `json:"id"`
	Paper reviewPaperView `json:"paper"`
}

func blindReviewFixture(t *testing.T) (*laraveltest.Client, models.User, models.Paper) {
	t.Helper()
	client := tests.New(t)
	reviewer := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Reviewer
		u.Name = "Pat Reviewer"
	})
	owner := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Author
		u.Name = "Zed Authorson"
		u.Email = "zed.authorson@secret.test"
	})
	paper := client.Create(factories.Paper.For(owner, "user"), func(p *models.Paper) {
		p.Title = "Blind Review Paper"
	})
	affiliation := "Secret University"
	client.Create(factories.PaperAuthor.For(paper, "paper"), func(a *models.PaperAuthor) {
		a.Name = "Yvonne Coauthor"
		a.Email = "yvonne.coauthor@secret.test"
		a.Affiliation = &affiliation
	})
	client.Create(factories.Review.For(paper, "paper").For(reviewer, "reviewer"))

	return client, reviewer, paper
}

func assertNoAuthorData(t *testing.T, res *webtest.Response) {
	t.Helper()
	for _, secret := range []string{
		"Zed Authorson",
		"zed.authorson@secret.test",
		"Yvonne Coauthor",
		"yvonne.coauthor@secret.test",
		"Secret University",
	} {
		res.AssertDontSee(secret)
	}
}

// assertNoAuthorProps fails if the reviewer-facing "paper" prop carries author
// data. Since model.Model is embedded, a loaded-but-nil relationship serializes
// as "name": null, so absent or null is fine — only real values are a leak.
func assertNoAuthorProps(t *testing.T, res *webtest.Response) {
	t.Helper()
	paper := res.Prop[map[string]any]("paper")
	for _, key := range []string{"authors", "user", "submitted_by"} {
		if v, ok := paper[key]; ok && v != nil {
			t.Errorf("paper.%s = %v in the reviewer props; want absent or null", key, v)
		}
	}
}

func TestReviewerSeesAssignedPapersWithoutAuthorData(t *testing.T) {
	client, reviewer, paper := blindReviewFixture(t)
	other := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	client.Create(factories.Review.For(other, "reviewer"))

	res := client.ActingAs(&reviewer).
		Get("/reviews").
		AssertInertia("Reviews/Index").
		AssertSee("Blind Review Paper")

	assertNoAuthorData(t, res)

	rows := res.Prop[[]reviewRowView]("reviews")
	if len(rows) != 1 {
		t.Fatalf("reviews = %+v, want exactly the one assigned paper", rows)
	}

	if rows[0].Paper.ID != paper.ID || rows[0].Paper.Title != "Blind Review Paper" {
		t.Errorf("row = %+v, want paper %d titled Blind Review Paper", rows[0], paper.ID)
	}
}

func TestReviewPageHidesAuthorData(t *testing.T) {
	client, reviewer, paper := blindReviewFixture(t)

	review, err := model.Query[models.Review]().
		WhereEq("paper_id", paper.ID).
		WhereEq("reviewer_id", reviewer.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	res := client.ActingAs(&reviewer).
		Get(fmt.Sprintf("/reviews/%d", review.ID)).
		AssertInertia("Reviews/Show").
		AssertSee("Blind Review Paper")

	assertNoAuthorData(t, res)

	assertNoAuthorProps(t, res)
}

func TestAssignedReviewerCanDownloadThePDF(t *testing.T) {
	client, reviewer, paper := blindReviewFixture(t)
	storage.Put(client.Context(), paper.FilePath, pdfBytes())

	client.ActingAs(&reviewer).
		Get(fmt.Sprintf("/papers/%d/file", paper.ID)).
		AssertOK().
		AssertSee("%PDF")

	stranger := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	client.ActingAs(&stranger).
		Get(fmt.Sprintf("/papers/%d/file", paper.ID)).
		AssertStatus(http.StatusForbidden)
}

func TestReviewersCannotSeeOtherReviewersReviews(t *testing.T) {
	client, reviewer, paper := blindReviewFixture(t)
	review, err := model.Query[models.Review]().
		WhereEq("paper_id", paper.ID).
		WhereEq("reviewer_id", reviewer.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	other := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	client.ActingAs(&other).
		Get(fmt.Sprintf("/reviews/%d", review.ID)).
		AssertStatus(http.StatusForbidden)

	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	client.ActingAs(&author).
		Get(fmt.Sprintf("/reviews/%d", review.ID)).
		AssertStatus(http.StatusForbidden)

	client.Get(fmt.Sprintf("/reviews/%d", review.ID)).AssertRedirect("/login")
	client.Get("/reviews").AssertRedirect("/login")
}

func responseValues(status string, reason string) url.Values {
	return url.Values{
		"status":         {status},
		"decline_reason": {reason},
	}
}

func TestReviewerAcceptsAnAssignment(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	review := client.Create(factories.Review.For(reviewer, "reviewer"))

	client.ActingAs(&reviewer).
		Post(fmt.Sprintf("/reviews/%d/response", review.ID), responseValues("accepted", "")).
		AssertRedirect(fmt.Sprintf("/reviews/%d", review.ID)).
		AssertFlash("status", "Assignment accepted. You can now write your review.")

	client.AssertDatabaseHas("reviews", db.Values{"id": review.ID, "status": "accepted"})
}

func TestReviewerDeclinesAnAssignment(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	review := client.Create(factories.Review.For(reviewer, "reviewer"), func(r *models.Review) {
		r.Status = models.ReviewAccepted
	})

	client.ActingAs(&reviewer).
		Post(fmt.Sprintf("/reviews/%d/response", review.ID), responseValues("declined", "Conflict of interest")).
		AssertRedirect(fmt.Sprintf("/reviews/%d", review.ID)).
		AssertFlash("status", "Assignment declined. The editors can now assign a replacement reviewer.")

	client.AssertDatabaseHas("reviews", db.Values{
		"id":             review.ID,
		"status":         "declined",
		"decline_reason": "Conflict of interest",
	})
}

func TestDeclineRequiresAReason(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	review := client.Create(factories.Review.For(reviewer, "reviewer"))

	client.ActingAs(&reviewer).
		Post(fmt.Sprintf("/reviews/%d/response", review.ID), responseValues("declined", "")).
		AssertInvalid("decline_reason")

	client.ActingAs(&reviewer).
		Post(fmt.Sprintf("/reviews/%d/response", review.ID), url.Values{"status": {"declined"}}).
		AssertInvalid("decline_reason")

	client.AssertDatabaseHas("reviews", db.Values{"id": review.ID, "status": "assigned"})
}

func TestCannotAnswerAnAnsweredAssignment(t *testing.T) {
	t.Run("a submitted review", func(t *testing.T) {
		client := tests.New(t)
		reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
		review := client.Create(factories.Review.For(reviewer, "reviewer"), func(r *models.Review) {
			r.Status = models.ReviewSubmitted
		})

		client.ActingAs(&reviewer).
			Post(fmt.Sprintf("/reviews/%d/response", review.ID), responseValues("accepted", "")).
			AssertInvalid("review")
		client.ActingAs(&reviewer).
			Post(fmt.Sprintf("/reviews/%d/response", review.ID), responseValues("declined", "Changed my mind")).
			AssertInvalid("review")

		client.AssertDatabaseHas("reviews", db.Values{"id": review.ID, "status": "submitted"})
	})

	t.Run("a declined assignment", func(t *testing.T) {
		client := tests.New(t)
		reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
		review := client.Create(factories.Review.For(reviewer, "reviewer"), func(r *models.Review) {
			r.Status = models.ReviewDeclined
		})

		client.ActingAs(&reviewer).
			Post(fmt.Sprintf("/reviews/%d/response", review.ID), responseValues("accepted", "")).
			AssertInvalid("review")

		client.AssertDatabaseHas("reviews", db.Values{"id": review.ID, "status": "declined"})
	})
}

func TestOnlyTheAssignedReviewerCanRespond(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	review := client.Create(factories.Review.For(reviewer, "reviewer"))
	other := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })

	client.Post(fmt.Sprintf("/reviews/%d/response", review.ID), responseValues("accepted", "")).
		AssertRedirect("/login")
	client.ActingAs(&other).
		Post(fmt.Sprintf("/reviews/%d/response", review.ID), responseValues("accepted", "")).
		AssertStatus(http.StatusForbidden)

	client.AssertDatabaseHas("reviews", db.Values{"id": review.ID, "status": "assigned"})
}

type paperReviewLoad struct {
	PaperID int64 `json:"paper_id"`
	Active  int64 `json:"active"`
}

func TestEditorSeesReplacementIsNeededAndCanFillTheSlot(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	paper := client.Create(factories.Paper)
	decliner := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Reviewer
		u.Name = "Declining Reviewer"
	})
	stayer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	replacement := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(decliner.ID, stayer.ID)).
		AssertRedirect(fmt.Sprintf("/papers/%d", paper.ID))

	declined, err := model.Query[models.Review]().
		WhereEq("paper_id", paper.ID).
		WhereEq("reviewer_id", decliner.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&decliner).
		Post(fmt.Sprintf("/reviews/%d/response", declined.ID), responseValues("declined", "Co-author conflict")).
		AssertRedirect(fmt.Sprintf("/reviews/%d", declined.ID))

	res := client.ActingAs(&editor).Get("/papers").AssertInertia("Papers/Index")
	loads := res.Prop[[]paperReviewLoad]("review_loads")
	found := false
	for _, load := range loads {
		if load.PaperID != paper.ID {
			continue
		}

		found = true
		if load.Active != 1 {
			t.Errorf("active reviews = %d, want 1 after a decline", load.Active)
		}
	}

	if !found {
		t.Errorf("review_loads = %+v, want an entry for paper %d", loads, paper.ID)
	}

	assign := client.ActingAs(&editor).
		Get(fmt.Sprintf("/papers/%d/reviews/create", paper.ID)).
		AssertInertia("Reviews/Create")

	if open := assign.Prop[int]("open_slots"); open != 1 {
		t.Errorf("open_slots = %d, want 1", open)
	}

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(replacement.ID, stayer.ID)).
		AssertInvalid("reviewer_ids")

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(decliner.ID)).
		AssertInvalid("reviewer_ids")

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/reviews", paper.ID), assignValues(replacement.ID)).
		AssertRedirect(fmt.Sprintf("/papers/%d", paper.ID))

	client.AssertDatabaseHas("reviews", db.Values{
		"paper_id":    paper.ID,
		"reviewer_id": replacement.ID,
		"status":      "assigned",
	})
	client.AssertDatabaseCount("reviews", 3)

	res = client.ActingAs(&editor).Get("/papers").AssertInertia("Papers/Index")
	loads = res.Prop[[]paperReviewLoad]("review_loads")
	for _, load := range loads {
		if load.PaperID == paper.ID && load.Active != 2 {
			t.Errorf("active reviews after replacement = %d, want 2", load.Active)
		}
	}
}
