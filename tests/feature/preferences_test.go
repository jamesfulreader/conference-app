package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func trackValues(trackIDs ...int64) url.Values {
	values := url.Values{}
	for i, id := range trackIDs {
		values.Set(fmt.Sprintf("track_ids[%d]", i), strconv.FormatInt(id, 10))
	}
	return values
}

func TestReviewerCanSetPreferredTracks(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	tracks := client.CreateMany(3, factories.Track)

	client.ActingAs(&reviewer).
		Put("/preferences", trackValues(tracks[0].ID, tracks[1].ID, tracks[2].ID)).
		AssertRedirect("/preferences").
		AssertFlash("status", "Preferred tracks saved.")

	client.AssertDatabaseCount("reviewer_tracks", 3)
	client.AssertDatabaseHas("reviewer_tracks", db.Values{"user_id": reviewer.ID, "track_id": tracks[0].ID})
	client.AssertDatabaseHas("reviewer_tracks", db.Values{"user_id": reviewer.ID, "track_id": tracks[2].ID})
}

func TestSetPreferredTracksReplacesPreviousChoices(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	tracks := client.CreateMany(2, factories.Track)
	client.Create(factories.ReviewerTrack.For("user", reviewer).For("track", tracks[0]))

	client.ActingAs(&reviewer).
		Put("/preferences", trackValues(tracks[1].ID)).
		AssertRedirect("/preferences")

	client.AssertDatabaseCount("reviewer_tracks", 1)
	client.AssertDatabaseHas("reviewer_tracks", db.Values{"user_id": reviewer.ID, "track_id": tracks[1].ID})
	client.AssertDatabaseMissing("reviewer_tracks", db.Values{"user_id": reviewer.ID, "track_id": tracks[0].ID})
}

func TestPreferredTracksRequireOneToThreeDistinctTracks(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	tracks := client.CreateMany(4, factories.Track)

	client.ActingAs(&reviewer).
		Put("/preferences", url.Values{}).
		AssertInvalid("track_ids")

	client.ActingAs(&reviewer).
		Put("/preferences", trackValues(tracks[0].ID, tracks[1].ID, tracks[2].ID, tracks[3].ID)).
		AssertInvalid("track_ids")

	client.ActingAs(&reviewer).
		Put("/preferences", trackValues(tracks[0].ID, tracks[0].ID)).
		AssertInvalid("track_ids.0")

	client.ActingAs(&reviewer).
		Put("/preferences", trackValues(999999)).
		AssertInvalid("track_ids.0")

	client.AssertDatabaseCount("reviewer_tracks", 0)
}

func TestOnlyReviewersCanSetPreferredTracks(t *testing.T) {
	client := tests.New(t)
	track := client.Create(factories.Track)

	t.Run("guests", func(t *testing.T) {
		client.Get("/preferences").AssertRedirect("/login")
		client.Put("/preferences", trackValues(track.ID)).AssertRedirect("/login")
	})

	author := client.Create(factories.User, func(u *models.User) { u.Role = models.Author })
	client.ActingAs(&author).Get("/preferences").AssertStatus(http.StatusForbidden)
	client.ActingAs(&author).
		Put("/preferences", trackValues(track.ID)).
		AssertStatus(http.StatusForbidden)

	client.AssertDatabaseCount("reviewer_tracks", 0)
}

func TestPreferencesPageShowsCurrentTracks(t *testing.T) {
	client := tests.New(t)
	reviewer := client.Create(factories.User, func(u *models.User) { u.Role = models.Reviewer })
	track := client.Create(factories.Track, func(tr *models.Track) { tr.Name = "Green Data Centres" })
	client.Create(factories.ReviewerTrack.For("user", reviewer).For("track", track))

	res := client.ActingAs(&reviewer).
		Get("/preferences").
		AssertInertia("Preferences/Edit")

	ids := res.Prop[[]int64]("track_ids")
	if len(ids) != 1 || ids[0] != track.ID {
		t.Errorf("track_ids = %v, want [%d]", ids, track.ID)
	}
}
