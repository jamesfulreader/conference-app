package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/jobs"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()

	// Review reminders go out once a UTC calendar day so each outstanding
	// review gets its 7-day and 1-day nudge exactly once.
	s.Job(jobs.SendReviewReminders{}).DailyAt("09:00")
}
