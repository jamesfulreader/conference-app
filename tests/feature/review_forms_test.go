package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func reviewFormValues() url.Values {
	return url.Values{
		"originality_score":               {"4"},
		"technical_quality_score":         {"5"},
		"relevance_score":                 {"3"},
		"presentation_score":              {"4"},
		"recommendation":                  {"accept"},
		"comments_to_author":              {"Solid work."},
		"confidential_comments_to_editor": {"Fits the track."},
	}
}

func TestReviewerSubmitsAReview(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	review := client.Create(factories.Review.For(reviewer, "reviewer"), func(r *models.Review) {
		r.Status = models.ReviewAccepted
	})

	client.ActingAs(&reviewer).
		Patch(fmt.Sprintf("/reviews/%d", review.ID), reviewFormValues()).
		AssertRedirect(fmt.Sprintf("/reviews/%d", review.ID)).
		AssertFlash("status", "Review submitted. You can update it until the due date.")

	client.AssertDatabaseHas("reviews", db.Values{
		"id":                              review.ID,
		"status":                          "submitted",
		"originality_score":               4,
		"technical_quality_score":         5,
		"relevance_score":                 3,
		"presentation_score":              4,
		"recommendation":                  "accept",
		"comments_to_author":              "Solid work.",
		"confidential_comments_to_editor": "Fits the track.",
	})

	updated, err := model.Find[models.Review](client.Context(), review.ID)
	if err != nil {
		t.Fatal(err)
	}

	if updated.SubmittedAt == nil {
		t.Error("expected submitted_at to be set")
	}
}

func TestSubmitRequiresAcceptingTheAssignmentFirst(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	assigned := client.Create(factories.Review.For(reviewer, "reviewer"))
	declined := client.Create(factories.Review.For(reviewer, "reviewer"), func(r *models.Review) {
		r.Status = models.ReviewDeclined
	})

	client.ActingAs(&reviewer).
		Patch(fmt.Sprintf("/reviews/%d", assigned.ID), reviewFormValues()).
		AssertInvalid("review")

	client.ActingAs(&reviewer).
		Patch(fmt.Sprintf("/reviews/%d", declined.ID), reviewFormValues()).
		AssertInvalid("review")

	client.AssertDatabaseHas("reviews", db.Values{"id": assigned.ID, "status": "assigned"})
	client.AssertDatabaseHas("reviews", db.Values{"id": declined.ID, "status": "declined"})
}

func TestReviewFormRequiresScoresAndRecommendation(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	review := client.Create(factories.Review.For(reviewer, "reviewer"), func(r *models.Review) {
		r.Status = models.ReviewAccepted
	})

	values := reviewFormValues()
	values.Del("recommendation")
	client.ActingAs(&reviewer).
		Patch(fmt.Sprintf("/reviews/%d", review.ID), values).
		AssertInvalid("recommendation")

	values = reviewFormValues()
	values.Set("originality_score", "6")
	client.ActingAs(&reviewer).
		Patch(fmt.Sprintf("/reviews/%d", review.ID), values).
		AssertInvalid("originality_score")

	values = reviewFormValues()
	values.Set("recommendation", "maybe")
	client.ActingAs(&reviewer).
		Patch(fmt.Sprintf("/reviews/%d", review.ID), values).
		AssertInvalid("recommendation")

	values = reviewFormValues()
	values.Del("presentation_score")
	client.ActingAs(&reviewer).
		Patch(fmt.Sprintf("/reviews/%d", review.ID), values).
		AssertInvalid("presentation_score")

	client.AssertDatabaseHas("reviews", db.Values{"id": review.ID, "status": "accepted"})
}

func TestReviewCanBeUpdatedUntilTheDueDate(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	now := client.Now()
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	review := client.Create(factories.Review.For(reviewer, "reviewer"), func(r *models.Review) {
		r.Status = models.ReviewAccepted
		r.DueAt = now.AddDate(0, 0, 1)
	})

	values := reviewFormValues()
	values.Set("comments_to_author", "First draft")
	client.ActingAs(&reviewer).
		Patch(fmt.Sprintf("/reviews/%d", review.ID), values).
		AssertRedirect(fmt.Sprintf("/reviews/%d", review.ID))

	first, err := model.Find[models.Review](client.Context(), review.ID)
	if err != nil {
		t.Fatal(err)
	}

	if first.SubmittedAt == nil {
		t.Fatal("expected submitted_at to be set after the first submit")
	}

	values.Set("comments_to_author", "Second draft")
	client.Travel(time.Hour)
	client.ActingAs(&reviewer).
		Patch(fmt.Sprintf("/reviews/%d", review.ID), values).
		AssertRedirect(fmt.Sprintf("/reviews/%d", review.ID))

	updated, err := model.Find[models.Review](client.Context(), review.ID)
	if err != nil {
		t.Fatal(err)
	}

	if updated.CommentsToAuthor == nil || *updated.CommentsToAuthor != "Second draft" {
		t.Errorf("comments_to_author = %v, want Second draft", updated.CommentsToAuthor)
	}

	if updated.SubmittedAt.Unix() != first.SubmittedAt.Unix() {
		t.Error("expected submitted_at to stay at the first submit")
	}

	client.Travel(48 * time.Hour)

	values.Set("comments_to_author", "Too late")
	client.ActingAs(&reviewer).
		Patch(fmt.Sprintf("/reviews/%d", review.ID), values).
		AssertInvalid("review")

	late, err := model.Find[models.Review](client.Context(), review.ID)
	if err != nil {
		t.Fatal(err)
	}

	if late.CommentsToAuthor == nil || *late.CommentsToAuthor != "Second draft" {
		t.Errorf("comments_to_author = %v after the deadline, want Second draft", late.CommentsToAuthor)
	}
}

func TestOnlyTheAssignedReviewerCanUpdateTheReview(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	review := client.Create(factories.Review.For(reviewer, "reviewer"), func(r *models.Review) {
		r.Status = models.ReviewAccepted
	})
	other := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })

	client.Patch(fmt.Sprintf("/reviews/%d", review.ID), reviewFormValues()).
		AssertRedirect("/login")
	client.ActingAs(&other).
		Patch(fmt.Sprintf("/reviews/%d", review.ID), reviewFormValues()).
		AssertStatus(http.StatusForbidden)

	client.AssertDatabaseHas("reviews", db.Values{"id": review.ID, "status": "accepted"})
}
