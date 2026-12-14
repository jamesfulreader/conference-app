package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/notifications"
	"app/tests"
)

func pdfBytes() []byte {
	return []byte("%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF\n")
}

func submissionValues(track models.Track) url.Values {
	return url.Values{
		"title":                        {"Sustainable Data Centres"},
		"abstract":                     {"A study of energy-aware scheduling in green data centres."},
		"keywords":                     {"green it, datacentres"},
		"track_id":                     {strconv.FormatInt(track.ID, 10)},
		"authors[0][name]":             {"Alice Author"},
		"authors[0][email]":            {"alice@test.ccis"},
		"authors[0][affiliation]":      {"Test University"},
		"authors[0][is_corresponding]": {"1"},
		"authors[1][name]":             {"Bob Coauthor"},
		"authors[1][email]":            {"bob@test.ccis"},
	}
}

func TestAuthorCanSubmitAPaper(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	sent := notificationtest.New(client)
	user := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	track := client.Create(factories.Track)

	res := client.ActingAs(&user).
		Upload("/papers", submissionValues(track), webtest.File{Field: "pdf", Name: "paper.pdf", Content: pdfBytes()})

	paper, err := model.Query[models.Paper]().WhereEq("title", "Sustainable Data Centres").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	res.AssertRedirect(fmt.Sprintf("/papers/%d", paper.ID)).AssertFlash("status", "Paper submitted. A confirmation email was sent to the corresponding author.")

	if paper.SubmittedBy != user.ID || paper.Status != models.StatusSubmitted {
		t.Errorf("paper = %+v, want submitted by user %d", paper, user.ID)
	}

	client.AssertDatabaseHas("paper_authors", db.Values{
		"paper_id":         paper.ID,
		"name":             "Alice Author",
		"email":            "alice@test.ccis",
		"is_corresponding": true,
		"position":         1,
	})
	client.AssertDatabaseHas("paper_authors", db.Values{
		"paper_id":         paper.ID,
		"name":             "Bob Coauthor",
		"is_corresponding": false,
		"position":         2,
	})

	client.Disk("local").AssertExists(paper.FilePath)

	sent.AssertSent(func(s notificationtest.Sent[notifications.PaperSubmitted]) bool {
		return s.Mail != nil &&
			s.Mail.HasTo("alice@test.ccis") &&
			strings.Contains(s.Mail.Subject, "Sustainable Data Centres")
	})
}

func TestSubmitRequiresAPDF(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	track := client.Create(factories.Track)

	client.ActingAs(&user).
		Post("/papers", submissionValues(track)).
		AssertInvalid("pdf")

	client.AssertDatabaseCount("papers", 0)
}

func TestSubmitRejectsNonPDFFiles(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	track := client.Create(factories.Track)

	client.ActingAs(&user).
		Upload("/papers", submissionValues(track), webtest.FakeFile("pdf", "paper.pdf", 10)).
		AssertInvalid("pdf")

	client.AssertDatabaseCount("papers", 0)
}

func TestSubmitRejectsOversizedPDFs(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	track := client.Create(factories.Track)
	client.Create(factories.Settings, func(s *models.Settings) { s.MaxPDFMB = 1 })

	oversized := append(pdfBytes(), make([]byte, 2<<20)...)

	client.ActingAs(&user).
		Upload("/papers", submissionValues(track), webtest.File{Field: "pdf", Name: "paper.pdf", Content: oversized}).
		AssertInvalid("pdf")

	client.AssertDatabaseCount("papers", 0)
}

func TestSubmitAfterTheDeadlineFails(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	track := client.Create(factories.Track)
	past := time.Now().Add(-24 * time.Hour)
	client.Create(factories.Settings, func(s *models.Settings) { s.SubmissionDeadline = &past })

	client.ActingAs(&user).
		Upload("/papers", submissionValues(track), webtest.File{Field: "pdf", Name: "paper.pdf", Content: pdfBytes()}).
		AssertInvalid("pdf")

	client.AssertDatabaseCount("papers", 0)
}

func TestSubmitRequiresExactlyOneCorrespondingAuthor(t *testing.T) {
	t.Run("no corresponding author", func(t *testing.T) {
		client := tests.New(t)
		user := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
		track := client.Create(factories.Track)

		values := submissionValues(track)
		values.Del("authors[0][is_corresponding]")

		client.ActingAs(&user).
			Upload("/papers", values, webtest.File{Field: "pdf", Name: "paper.pdf", Content: pdfBytes()}).
			AssertInvalid("authors")

		client.AssertDatabaseCount("papers", 0)
	})

	t.Run("two corresponding authors", func(t *testing.T) {
		client := tests.New(t)
		user := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
		track := client.Create(factories.Track)

		values := submissionValues(track)
		values.Set("authors[1][is_corresponding]", "1")

		client.ActingAs(&user).
			Upload("/papers", values, webtest.File{Field: "pdf", Name: "paper.pdf", Content: pdfBytes()}).
			AssertInvalid("authors")

		client.AssertDatabaseCount("papers", 0)
	})
}

func TestSubmitRequiresAtLeastOneAuthor(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	track := client.Create(factories.Track)

	values := url.Values{
		"title":    {"Solo Paper"},
		"abstract": {"An abstract."},
		"track_id": {strconv.FormatInt(track.ID, 10)},
	}

	client.ActingAs(&user).
		Upload("/papers", values, webtest.File{Field: "pdf", Name: "paper.pdf", Content: pdfBytes()}).
		AssertInvalid("authors")

	client.AssertDatabaseCount("papers", 0)
}

func TestSubmitRequiresTitleAbstractAndTrack(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })

	values := url.Values{
		"authors[0][name]":             {"Alice Author"},
		"authors[0][email]":            {"alice@test.ccis"},
		"authors[0][is_corresponding]": {"1"},
	}

	client.ActingAs(&user).
		Upload("/papers", values, webtest.File{Field: "pdf", Name: "paper.pdf", Content: pdfBytes()}).
		AssertInvalid("title", "abstract", "track_id")

	client.AssertDatabaseCount("papers", 0)
}

func TestAuthorsCannotSeeOtherAuthorsPapers(t *testing.T) {
	client := tests.New(t)
	stranger := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	owner := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For("user", owner))

	client.ActingAs(&stranger).Get(fmt.Sprintf("/papers/%d", paper.ID)).AssertStatus(403)
	client.ActingAs(&stranger).Get(fmt.Sprintf("/papers/%d/file", paper.ID)).AssertStatus(403)
	client.ActingAs(&stranger).Delete(fmt.Sprintf("/papers/%d", paper.ID)).AssertStatus(403)

	if paper.Status != models.StatusSubmitted {
		t.Errorf("paper status = %s, want submitted", paper.Status)
	}
}

func TestAuthorCanViewOwnPaper(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For("user", user), func(p *models.Paper) {
		p.Title = "My Green Paper"
	})

	client.ActingAs(&user).
		Get(fmt.Sprintf("/papers/%d", paper.ID)).
		AssertInertia("Papers/Show").
		AssertProp("paper.title", "My Green Paper")
}

func TestAuthorsOnlySeeTheirOwnPapersInTheList(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	stranger := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	mine := client.Create(factories.Paper.For("user", user), func(p *models.Paper) {
		p.Title = "My Green Paper"
	})
	theirs := client.Create(factories.Paper.For("user", stranger), func(p *models.Paper) {
		p.Title = "Someone Elses Paper"
	})

	res := client.ActingAs(&user).Get("/papers").AssertInertia("Papers/Index")

	papers := res.Prop[[]models.Paper]("papers")
	if len(papers) != 1 || papers[0].ID != mine.ID || papers[0].ID == theirs.ID {
		t.Errorf("papers = %+v, want only paper %d", papers, mine.ID)
	}
}

func TestAuthorCanWithdrawAnActivePaper(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For("user", user))

	client.ActingAs(&user).
		Delete(fmt.Sprintf("/papers/%d", paper.ID)).
		AssertRedirect(fmt.Sprintf("/papers/%d", paper.ID))

	client.AssertDatabaseHas("papers", db.Values{"id": paper.ID, "status": "withdrawn"})
}

func TestEditorsSeeAllPapers(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	stranger := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	mine := client.Create(factories.Paper.For("user", editor), func(p *models.Paper) {
		p.Title = "Editor Paper"
	})
	theirs := client.Create(factories.Paper.For("user", stranger), func(p *models.Paper) {
		p.Title = "Someone Elses Paper"
	})

	res := client.ActingAs(&editor).Get("/papers").AssertInertia("Papers/Index")

	papers := res.Prop[[]models.Paper]("papers")
	if len(papers) != 2 {
		t.Fatalf("papers = %+v, want both papers", papers)
	}

	ids := map[int64]bool{papers[0].ID: true, papers[1].ID: true}
	if !ids[mine.ID] || !ids[theirs.ID] {
		t.Errorf("papers = %+v, want papers %d and %d", papers, mine.ID, theirs.ID)
	}
}

func TestEditorsCanFilterPapersByTrackAndStatus(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	track := client.Create(factories.Track)
	otherTrack := client.Create(factories.Track)
	inTrack := client.Create(factories.Paper.For("user", editor).For("track", track), func(p *models.Paper) {
		p.Title = "In Track"
	})
	client.Create(factories.Paper.For("user", editor).For("track", otherTrack), func(p *models.Paper) {
		p.Title = "Other Track"
	})
	client.Create(factories.Paper.For("user", editor).For("track", track).State(factories.Withdrawn), func(p *models.Paper) {
		p.Title = "Withdrawn In Track"
	})

	res := client.ActingAs(&editor).
		Get(fmt.Sprintf("/papers?track_id=%d&status=submitted", track.ID)).
		AssertInertia("Papers/Index")

	papers := res.Prop[[]models.Paper]("papers")
	if len(papers) != 1 || papers[0].ID != inTrack.ID {
		t.Errorf("papers = %+v, want only paper %d", papers, inTrack.ID)
	}
}

func TestAuthorCannotWithdrawAWithdrawnPaper(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For("user", user).State(factories.Withdrawn))

	client.ActingAs(&user).
		Delete(fmt.Sprintf("/papers/%d", paper.ID)).
		AssertInvalid("paper")

	client.AssertDatabaseHas("papers", db.Values{"id": paper.ID, "status": "withdrawn"})
}
