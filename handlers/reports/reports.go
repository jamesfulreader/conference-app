package reports

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type TrackCount struct {
	TrackID     int64  `json:"track_id"`
	TrackName   string `json:"track_name"`
	Total       int64  `json:"total"`
	Accepted    int64  `json:"accepted"`
	Rejected    int64  `json:"rejected"`
	UnderReview int64  `json:"under_review"`
	Pending     int64  `json:"pending"`
}

type StatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

type ReviewerLoad struct {
	ReviewerID   int64  `json:"reviewer_id"`
	ReviewerName string `json:"reviewer_name"`
	Active       int64  `json:"active"`
	Submitted    int64  `json:"submitted"`
	Total        int64  `json:"total"`
}

type Summary struct {
	TotalPapers   int64   `json:"total_papers"`
	DecidedPapers int64   `json:"decided_papers"`
	AcceptRate    float64 `json:"accept_rate"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.Chair && user.Role != models.Editor {
		return web.Abort(403)
	}

	summary, err := buildSummary(r)
	if err != nil {
		return web.Fail(err)
	}

	byTrack, err := buildByTrack(r)
	if err != nil {
		return web.Fail(err)
	}

	byStatus, err := buildByStatus(r)
	if err != nil {
		return web.Fail(err)
	}

	workload, err := buildWorkload(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reports/Show", inertia.Props{
		"user":      user,
		"summary":   summary,
		"by_track":  byTrack,
		"by_status": byStatus,
		"workload":  workload,
	})
}

func buildSummary(r *web.Request) (Summary, error) {
	total, err := model.Query[models.Paper]().Count(r)
	if err != nil {
		return Summary{}, err
	}

	accepted, err := model.Query[models.Paper]().WhereEq("status", models.StatusAccepted).Count(r)
	if err != nil {
		return Summary{}, err
	}

	rejected, err := model.Query[models.Paper]().WhereEq("status", models.StatusRejected).Count(r)
	if err != nil {
		return Summary{}, err
	}

	decided := int64(accepted + rejected)
	var rate float64
	if decided > 0 {
		rate = float64(accepted) / float64(decided)
	}

	return Summary{
		TotalPapers:   int64(total),
		DecidedPapers: decided,
		AcceptRate:    rate,
	}, nil
}

func buildByTrack(r *web.Request) ([]TrackCount, error) {
	tracks, err := model.Query[models.Track]().OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}

	rows := make([]TrackCount, 0, len(tracks))
	for _, track := range tracks {
		row := TrackCount{TrackID: track.ID, TrackName: track.Name}

		total, err := model.Query[models.Paper]().WhereEq("track_id", track.ID).Count(r)
		if err != nil {
			return nil, err
		}
		row.Total = int64(total)

		accepted, err := model.Query[models.Paper]().
			WhereEq("track_id", track.ID).
			WhereEq("status", models.StatusAccepted).
			Count(r)
		if err != nil {
			return nil, err
		}
		row.Accepted = int64(accepted)

		rejected, err := model.Query[models.Paper]().
			WhereEq("track_id", track.ID).
			WhereEq("status", models.StatusRejected).
			Count(r)
		if err != nil {
			return nil, err
		}
		row.Rejected = int64(rejected)

		underReview, err := model.Query[models.Paper]().
			WhereEq("track_id", track.ID).
			WhereEq("status", models.StatusUnderReview).
			Count(r)
		if err != nil {
			return nil, err
		}
		row.UnderReview = int64(underReview)

		pending, err := model.Query[models.Paper]().
			WhereEq("track_id", track.ID).
			WhereEq("status", models.StatusSubmitted).
			Count(r)
		if err != nil {
			return nil, err
		}
		row.Pending = int64(pending)

		rows = append(rows, row)
	}

	return rows, nil
}

func buildByStatus(r *web.Request) ([]StatusCount, error) {
	statuses := []models.PaperStatus{
		models.StatusSubmitted,
		models.StatusUnderReview,
		models.StatusReviewed,
		models.StatusAccepted,
		models.StatusRejected,
		models.StatusReturned,
		models.StatusCameraReady,
		models.StatusWithdrawn,
	}

	rows := make([]StatusCount, 0, len(statuses))
	for _, status := range statuses {
		count, err := model.Query[models.Paper]().WhereEq("status", status).Count(r)
		if err != nil {
			return nil, err
		}
		rows = append(rows, StatusCount{Status: string(status), Count: int64(count)})
	}

	return rows, nil
}

func buildWorkload(r *web.Request) ([]ReviewerLoad, error) {
	reviewers, err := model.Query[models.User]().WhereEq("role", models.Reviewer).OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}

	rows := make([]ReviewerLoad, 0, len(reviewers))
	for _, reviewer := range reviewers {
		row := ReviewerLoad{ReviewerID: reviewer.ID, ReviewerName: reviewer.Name}

		active, err := activeReviewCount(r, reviewer.ID)
		if err != nil {
			return nil, err
		}
		row.Active = int64(active)

		submitted, err := model.Query[models.Review]().
			WhereEq("reviewer_id", reviewer.ID).
			WhereEq("status", models.ReviewSubmitted).
			Count(r)
		if err != nil {
			return nil, err
		}
		row.Submitted = int64(submitted)

		row.Total = row.Active + row.Submitted

		rows = append(rows, row)
	}

	return rows, nil
}

func activeReviewCount(r *web.Request, reviewerID int64) (int, error) {
	count := 0
	for _, status := range models.ActiveReviewStatuses() {
		n, err := model.Query[models.Review]().
			WhereEq("reviewer_id", reviewerID).
			WhereEq("status", status).
			Count(r)
		if err != nil {
			return 0, err
		}
		count += n
	}
	return count, nil
}
