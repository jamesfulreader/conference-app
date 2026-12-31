package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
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

func reviewedPaper(t *testing.T, client *laraveltest.Client) models.Paper {
	t.Helper()
	author := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Author
		u.Name = "Owner Author"
		u.Email = "owner.author@ccis.test"
	})
	paper := client.Create(factories.Paper.For(author, "user"), func(p *models.Paper) {
		p.Title = "Reviewed Paper"
		p.Status = models.StatusReviewed
	})
	client.Create(factories.PaperAuthor.For(paper, "paper"), func(a *models.PaperAuthor) {
		a.Name = "Corresponding Person"
		a.Email = "corresponding.author@ccis.test"
		a.IsCorresponding = true
	})
	reviewerA := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	reviewerB := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	client.Create(factories.Review.For(paper, "paper").For(reviewerA, "reviewer"), func(r *models.Review) {
		r.Status = models.ReviewSubmitted
		r.CommentsToAuthor = stringPtr("This is reviewer A's public comment.")
		r.ConfidentialCommentsToEditor = stringPtr("Reviewer A confidential note for editor only.")
	})
	client.Create(factories.Review.For(paper, "paper").For(reviewerB, "reviewer"), func(r *models.Review) {
		r.Status = models.ReviewSubmitted
		r.CommentsToAuthor = stringPtr("Reviewer B's public comment.")
		r.ConfidentialCommentsToEditor = stringPtr("Reviewer B confidential note for editor only.")
	})
	return paper
}

func stringPtr(s string) *string { return &s }

func TestEditorCanRecordAnAcceptDecision(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	paper := reviewedPaper(t, client)

	res := client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/decision", paper.ID), url.Values{
			"decision": {"accept"},
			"note":     {"Looks great, please prepare a camera-ready version."},
		})

	res.AssertRedirect(fmt.Sprintf("/papers/%d", paper.ID)).
		AssertFlash("status", "Decision recorded and the corresponding author has been notified.")

	updated, err := model.Find[models.Paper](client.Context(), paper.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.StatusAccepted {
		t.Errorf("paper status = %s, want accepted", updated.Status)
	}

	sent.AssertSent(func(s notificationtest.Sent[notifications.PaperDecision]) bool {
		if s.Mail == nil || !s.Mail.HasTo("corresponding.author@ccis.test") {
			return false
		}
		if !strings.Contains(s.Mail.Subject, "Reviewed Paper") {
			return false
		}
		// Author must get the editor note and the reviewer comments, but never
		// confidential comments or reviewer names/emails.
		body := s.Mail.Text
		return strings.Contains(body, "Looks great") &&
			strings.Contains(body, "reviewer A's public comment.") &&
			strings.Contains(body, "Reviewer B's public comment.") &&
			!strings.Contains(body, "Confidential note for editor only") &&
			!strings.Contains(body, "reviewer A confidential") &&
			!strings.Contains(body, "reviewer B confidential")
	})

	sent.AssertNotSentTo[notifications.PaperDecision](&models.User{Email: "owner.author@ccis.test"})
}

func TestEditorCanRecordARejectionDecision(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	paper := reviewedPaper(t, client)

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/decision", paper.ID), url.Values{
			"decision": {"reject"},
			"note":     {"Out of scope."},
		}).
		AssertRedirect(fmt.Sprintf("/papers/%d", paper.ID))

	updated, err := model.Find[models.Paper](client.Context(), paper.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.StatusRejected {
		t.Errorf("paper status = %s, want rejected", updated.Status)
	}
}

func TestEditorCanReturnAPaperForRevision(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	paper := reviewedPaper(t, client)

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/decision", paper.ID), url.Values{
			"decision": {"revise"},
			"note":     {"Please clarify the methodology."},
		}).
		AssertRedirect(fmt.Sprintf("/papers/%d", paper.ID))

	updated, err := model.Find[models.Paper](client.Context(), paper.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.StatusReturned {
		t.Errorf("paper status = %s, want returned", updated.Status)
	}
}

func TestDecisionRequiresAValidValue(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	paper := reviewedPaper(t, client)

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/decision", paper.ID), url.Values{"decision": {"ship-it"}}).
		AssertInvalid("decision")

	updated, err := model.Find[models.Paper](client.Context(), paper.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.StatusReviewed {
		t.Errorf("paper status = %s, want unchanged reviewed", updated.Status)
	}
}

func TestDecisionOnNonReviewedPaperIsRejected(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For(author, "user"), func(p *models.Paper) {
		p.Status = models.StatusSubmitted
	})

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/decision", paper.ID), url.Values{"decision": {"accept"}}).
		AssertInvalid("paper")

	updated, err := model.Find[models.Paper](client.Context(), paper.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.StatusSubmitted {
		t.Errorf("paper status = %s, want unchanged submitted", updated.Status)
	}
}

func TestOnlyEditorsCanRecordADecision(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	paper := reviewedPaper(t, client)

	client.Post(fmt.Sprintf("/papers/%d/decision", paper.ID), url.Values{"decision": {"accept"}}).
		AssertRedirect("/login")

	client.ActingAs(&author).
		Post(fmt.Sprintf("/papers/%d/decision", paper.ID), url.Values{"decision": {"accept"}}).
		AssertStatus(http.StatusForbidden)
	client.ActingAs(&reviewer).
		Post(fmt.Sprintf("/papers/%d/decision", paper.ID), url.Values{"decision": {"accept"}}).
		AssertStatus(http.StatusForbidden)
}

func TestAuthorCanResubmitAReturnedPaper(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For(author, "user"), func(p *models.Paper) {
		p.Status = models.StatusReturned
		p.Title = "Returned Paper"
	})
	originalPath := paper.FilePath
	storage.Put(client.Context(), originalPath, pdfBytes())

	client.ActingAs(&author).
		Upload(fmt.Sprintf("/papers/%d/resubmissions", paper.ID), url.Values{}, webtest.File{
			Field: "pdf", Name: "revised.pdf", Content: pdfBytes(),
		}).
		AssertRedirect(fmt.Sprintf("/papers/%d", paper.ID))

	updated, err := model.Find[models.Paper](client.Context(), paper.ID)
	if err != nil {
		t.Fatal(err)
	}

	if updated.Status != models.StatusSubmitted {
		t.Errorf("paper status = %s, want submitted after resubmit", updated.Status)
	}
	if updated.FilePath == originalPath {
		t.Errorf("file_path unchanged: still %s", updated.FilePath)
	}

	client.Disk("local").AssertExists(updated.FilePath)
}

func TestResubmitRequiresAPDF(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For(author, "user"), func(p *models.Paper) {
		p.Status = models.StatusReturned
	})

	client.ActingAs(&author).
		Post(fmt.Sprintf("/papers/%d/resubmissions", paper.ID), url.Values{}).
		AssertInvalid("pdf")

	updated, err := model.Find[models.Paper](client.Context(), paper.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.StatusReturned {
		t.Errorf("paper status = %s, want unchanged returned", updated.Status)
	}
}

func TestResubmitFromNonReturnedStateIsRejected(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For(author, "user"), func(p *models.Paper) {
		p.Status = models.StatusSubmitted
	})

	client.ActingAs(&author).
		Upload(fmt.Sprintf("/papers/%d/resubmissions", paper.ID), url.Values{}, webtest.File{
			Field: "pdf", Name: "revised.pdf", Content: pdfBytes(),
		}).
		AssertInvalid("paper")
}

func TestOnlyTheAuthorCanResubmit(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	stranger := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For(owner, "user"), func(p *models.Paper) {
		p.Status = models.StatusReturned
	})

	client.ActingAs(&stranger).
		Upload(fmt.Sprintf("/papers/%d/resubmissions", paper.ID), url.Values{}, webtest.File{
			Field: "pdf", Name: "revised.pdf", Content: pdfBytes(),
		}).
		AssertStatus(http.StatusForbidden)
}

func TestAuthorCanUploadACameraReadyForAnAcceptedPaper(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For(author, "user"), func(p *models.Paper) {
		p.Status = models.StatusAccepted
		p.Title = "Accepted Paper"
	})

	client.ActingAs(&author).
		Upload(fmt.Sprintf("/papers/%d/camera-ready", paper.ID), url.Values{}, webtest.File{
			Field: "pdf", Name: "camera.pdf", Content: pdfBytes(),
		}).
		AssertRedirect(fmt.Sprintf("/papers/%d", paper.ID))

	updated, err := model.Find[models.Paper](client.Context(), paper.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.StatusCameraReady {
		t.Errorf("paper status = %s, want camera_ready", updated.Status)
	}
	if updated.CameraReadyPath == nil || *updated.CameraReadyPath == "" {
		t.Errorf("camera_ready_path not set: %+v", updated.CameraReadyPath)
	}
	client.Disk("local").AssertExists(*updated.CameraReadyPath)
}

func TestCameraReadyFromNonAcceptedStateIsRejected(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For(author, "user"), func(p *models.Paper) {
		p.Status = models.StatusSubmitted
	})

	client.ActingAs(&author).
		Upload(fmt.Sprintf("/papers/%d/camera-ready", paper.ID), url.Values{}, webtest.File{
			Field: "pdf", Name: "camera.pdf", Content: pdfBytes(),
		}).
		AssertInvalid("paper")
}

func TestOnlyTheAuthorCanUploadACameraReady(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	stranger := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For(owner, "user"), func(p *models.Paper) {
		p.Status = models.StatusAccepted
	})

	client.ActingAs(&stranger).
		Upload(fmt.Sprintf("/papers/%d/camera-ready", paper.ID), url.Values{}, webtest.File{
			Field: "pdf", Name: "camera.pdf", Content: pdfBytes(),
		}).
		AssertStatus(http.StatusForbidden)
}

func TestIllegalTransitionIsRejected(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For(author, "user"), func(p *models.Paper) {
		p.Status = models.StatusSubmitted
	})

	err := models.Transition(client.Context(), &paper, models.StatusCameraReady, nil, nil)
	if err == nil {
		t.Fatal("Transition(submitted → camera_ready) returned nil; want illegal-transition error")
	}

	updated, err := model.Find[models.Paper](client.Context(), paper.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.StatusSubmitted {
		t.Errorf("paper status = %s, want unchanged submitted", updated.Status)
	}
}

func TestWithdrawFromAClosedPaperIsRejected(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For(author, "user"), func(p *models.Paper) {
		p.Status = models.StatusWithdrawn
	})

	client.ActingAs(&author).
		Delete(fmt.Sprintf("/papers/%d", paper.ID)).
		AssertInvalid("paper")

	client.AssertDatabaseHas("papers", db.Values{"id": paper.ID, "status": "withdrawn"})
}

func TestEveryTransitionRecordsAHistoryRow(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For(author, "user"), func(p *models.Paper) {
		p.Status = models.StatusSubmitted
	})

	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })

	// submitted → reviewed is illegal, so walk through under_review first.
	updated, err := model.Find[models.Paper](client.Context(), paper.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := models.Transition(client.Context(), &updated, models.StatusUnderReview, nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := models.Transition(client.Context(), &updated, models.StatusReviewed, nil, nil); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/decision", paper.ID), url.Values{"decision": {"revise"}, "note": {"Round 1"}}).
		AssertRedirect(fmt.Sprintf("/papers/%d", paper.ID))

	client.ActingAs(&author).
		Upload(fmt.Sprintf("/papers/%d/resubmissions", paper.ID), url.Values{}, webtest.File{
			Field: "pdf", Name: "v2.pdf", Content: pdfBytes(),
		}).
		AssertRedirect(fmt.Sprintf("/papers/%d", paper.ID))

	// Walk through review again.
	updated, err = model.Find[models.Paper](client.Context(), paper.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := models.Transition(client.Context(), &updated, models.StatusUnderReview, nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := models.Transition(client.Context(), &updated, models.StatusReviewed, nil, nil); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&editor).
		Post(fmt.Sprintf("/papers/%d/decision", paper.ID), url.Values{"decision": {"accept"}}).
		AssertRedirect(fmt.Sprintf("/papers/%d", paper.ID))

	events, err := model.Query[models.PaperStatusEvent]().
		WhereEq("paper_id", paper.ID).
		OrderBy("id").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	want := []struct {
		from models.PaperStatus
		to   models.PaperStatus
	}{
		{models.StatusSubmitted, models.StatusUnderReview},
		{models.StatusUnderReview, models.StatusReviewed},
		{models.StatusReviewed, models.StatusReturned},
		{models.StatusReturned, models.StatusSubmitted},
		{models.StatusSubmitted, models.StatusUnderReview},
		{models.StatusUnderReview, models.StatusReviewed},
		{models.StatusReviewed, models.StatusAccepted},
	}

	if len(events) != len(want) {
		t.Fatalf("history has %d rows, want %d (%+v)", len(events), len(want), events)
	}
	for i, w := range want {
		if events[i].FromStatus == nil || *events[i].FromStatus != w.from || events[i].ToStatus != w.to {
			t.Errorf("event %d = %s→%s, want %s→%s", i, ptrStatus(events[i].FromStatus), events[i].ToStatus, w.from, w.to)
		}
	}

	var found bool
	for _, e := range events {
		if e.Note != nil && *e.Note == "Round 1" {
			found = true
		}
	}
	if !found {
		t.Errorf("history did not record the editor note: %+v", events)
	}
}

func ptrStatus(s *models.PaperStatus) models.PaperStatus {
	if s == nil {
		return ""
	}
	return *s
}

func TestPaperShowRendersStatusHistory(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	paper := client.Create(factories.Paper.For(author, "user"), func(p *models.Paper) {
		p.Title = "Paper With History"
	})
	client.Create(factories.PaperStatusEvent.For(paper, "paper"), func(e *models.PaperStatusEvent) {
		from := models.StatusSubmitted
		e.FromStatus = &from
		e.ToStatus = models.StatusUnderReview
	})
	client.Create(factories.PaperStatusEvent.For(paper, "paper"), func(e *models.PaperStatusEvent) {
		from := models.StatusUnderReview
		e.FromStatus = &from
		e.ToStatus = models.StatusReviewed
	})

	res := client.ActingAs(&author).
		Get(fmt.Sprintf("/papers/%d", paper.ID)).
		AssertInertia("Papers/Show").
		AssertSee("Paper With History")

	type eventView struct {
		FromStatus *string `json:"from_status"`
		ToStatus   string  `json:"to_status"`
	}

	events := res.Prop[[]eventView]("history")
	if len(events) != 2 {
		t.Fatalf("history prop = %+v, want 2 entries", events)
	}

	if events[0].FromStatus == nil || *events[0].FromStatus != "submitted" || events[0].ToStatus != "under_review" {
		t.Errorf("event 0 = %+v, want submitted → under_review", events[0])
	}
	if events[1].FromStatus == nil || *events[1].FromStatus != "under_review" || events[1].ToStatus != "reviewed" {
		t.Errorf("event 1 = %+v, want under_review → reviewed", events[1])
	}
}
