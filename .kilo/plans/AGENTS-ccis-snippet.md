
## CCIS (this application)

This app is CCIS, a conference coordinator system: authors submit papers, editors assign two blind
reviewers, reviewers submit reviews, editors decide, accepted papers go camera-ready.

- Product spec, roles, business rules and the Paper state machine: `docs/ccis-spec.md`
- Milestones and decisions: `docs/BUILD_PLAN.md` — work one milestone at a time
- Domain terms: Paper, PaperAuthor, Review, Track, ReviewerTrack; roles author / reviewer / editor / chair
- Paper statuses: submitted, under_review, reviewed, accepted, rejected, returned, camera_ready, withdrawn
- Blind review: reviewer-facing responses never include author identities
- Local database is SQLite (`storage/database.sqlite`)
