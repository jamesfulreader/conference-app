package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestDashboardRedirectsReviewersToTheirDashboard(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })

	client.ActingAs(&reviewer).Get("/dashboard").AssertRedirect("/dashboard/reviewer")
}

func TestDashboardRedirectsEditorsAndChairs(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User, func(u *models.User) { u.Role = models.Editor })
	client.ActingAs(&editor).Get("/dashboard").AssertRedirect("/dashboard/editor")

	client2 := tests.New(t)
	chair := client2.Create(factories.User, func(u *models.User) { u.Role = models.Chair })
	client2.ActingAs(&chair).Get("/dashboard").AssertRedirect("/dashboard/editor")
}

func TestAuthorDashboardRenders(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })

	client.ActingAs(&author).Get("/dashboard").AssertOK().AssertInertia("Dashboard").
		AssertProp("stats.papers", 0.0)
}

func TestWelcomePageExposesAppName(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/")
	res.AssertOK().AssertInertia("Welcome")
	if name := res.Prop[string]("name"); name == "" {
		t.Errorf("expected welcome page to expose app name, got empty string")
	}
}
