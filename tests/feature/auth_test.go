package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestUsersCanRegister(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Test Author"},
		"email":                 {"author@test.ccis"},
		"affiliation":           {"Test University"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).AssertRedirect("/dashboard")

	client.AssertDatabaseHas("users", db.Values{"email": "author@test.ccis"})
}

func TestUsersCanLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Reviewer
	})

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/dashboard/reviewer").AssertAuthenticatedAs(&user)
}

func TestAuthorCannotAccessEditorDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) {
		u.Role = models.Author
	})

	client.ActingAs(&user).Get("/dashboard/editor").AssertStatus(http.StatusForbidden)
}

func TestRegistrationDefaultsToAuthor(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"New Author"},
		"email":                 {"newauthor@test.ccis"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).AssertRedirect("/dashboard")

	client.AssertDatabaseHas("users", db.Values{"email": "newauthor@test.ccis", "role": "author"})
}

func TestAuthenticatedUserCanLogout(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/logout", url.Values{}).AssertRedirect("/").AssertGuest()
}

func TestLoginWithWrongPasswordFails(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"wrongpassword"},
	}).AssertInvalid("email")
}
