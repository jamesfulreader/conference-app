package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_add_role_and_affiliation_to_users_table", Run: addRoleAndAffiliationToUsers},
	{Name: "0001_01_01_000004_create_tracks_table", Run: createTracksTable},
	{Name: "0001_01_01_000005_create_reviewer_tracks_table", Run: createReviewerTracksTable},
	{Name: "0001_01_01_000006_create_settings_table", Run: createSettingsTable},
	{Name: "0001_01_01_000007_create_papers_table", Run: createPapersTable},
	{Name: "0001_01_01_000008_create_paper_authors_table", Run: createPaperAuthorsTable},
	{Name: "0001_01_01_000009_create_reviews_table", Run: createReviewsTable},
	{Name: "0001_01_01_000010_create_paper_status_events_table", Run: createPaperStatusEventsTable},
	{Name: "0001_01_01_000011_create_venues_table", Run: createVenuesTable},
	{Name: "0001_01_01_000012_create_sessions_table", Run: createProgramSessionsTable},
	{Name: "0001_01_01_000013_create_schedule_entries_table", Run: createScheduleEntriesTable},
	{Name: "0001_01_01_000014_create_workshops_table", Run: createWorkshopsTable},
	{Name: "0001_01_01_000015_create_workshop_enrollments_table", Run: createWorkshopEnrollmentsTable},
}
