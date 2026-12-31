# CCIS build plan

Work one milestone at a time. Tick a box only after the verification commands pass, then commit.

## M0 — Scaffold sanity
- [x] Switch database from PostgreSQL to SQLite (`storage/database.sqlite`) as the installation docs describe
- [ ] `laravel migrate` runs; register + login work at http://127.0.0.1:8000
- [x] Verification commands all pass; first commit made

## M1 — Roles, tracks, seed data
- [x] `role` + `affiliation` on users; new sign-ups are `author`
- [x] Track model + migration + factory; ReviewerTrack link
- [x] Settings (submission deadline, review window 21 days, max PDF size)
- [x] Role-based nav and a dashboard page per role
- [x] Seeder per the spec (chair, editors, reviewers, authors, tracks — papers in M2)
- [x] Feature tests: role gates (an author can't open editor pages, etc.)

## M2 — Submit paper (author)
- [x] Paper + PaperAuthor models, migrations, factories
- [x] Submit form: title, abstract, keywords, track, co-author rows, corresponding author, PDF upload (local disk)
- [x] Validation per business rule 1 (PDF only, size, deadline, one corresponding author)
- [x] My papers list + paper detail; authors see only their own papers (policy)
- [x] Withdraw from any active state
- [x] Confirmation notification on submit
- [x] Feature tests for happy path, each validation failure, and access to someone else's paper (403)

## M3 — Assign reviewers (editor)
- [x] Papers table with track/status filters
- [x] Assign screen showing each reviewer's tracks and active load
- [x] Enforce: exactly 2 reviewers, ≤4 active per reviewer, no conflict of interest; due date = today + window
- [x] Paper moves `submitted → under_review`; reviewers notified
- [x] Feature tests for each rule

## M4 — Reviews (reviewer)
- [x] Reviewer sets 1–3 preferred tracks
- [x] Assigned papers list + PDF download — **no author data in props** (blind review)
- [x] Accept / decline (with reason / conflict of interest); editor sees a replacement is needed
- [x] Review form (scores, recommendation, comments to author, confidential comments); update until due date
- [x] When both reviews submitted → `reviewed`; editors notified
- [x] Feature tests, including one that asserts author names/emails are absent from reviewer responses

## M5 — Decisions and the rest of the life cycle
- [x] Editor decision: accept / reject / revise with note → author notified with comments_to_author only
- [x] `returned → submitted` via resubmission (new PDF)
- [x] `accepted → camera_ready` via final PDF upload
- [x] All transitions go through the single transition function; illegal ones rejected and tested
- [x] Status history shown on paper detail

## M6 — Reminders
- [x] Background job that emails reviewers with outstanding reviews 7 days and 1 day before due (use the queues/scheduling approach from the docs; wire the worker/scheduler into the container — see **Containerized runtime** in `AGENTS.md`)
- [x] Test the job's selection logic with fixed dates

## M7 — Stretch (pick any)
- [x] Schedule: venues, sessions, assign accepted papers, printable program
- [x] Workshops: proposals, selection, attendee enrolment with capacity
- [x] Reports: counts by track/status, acceptance rate, reviewer workload

## M8 — Chair admin (the three spec features still missing from MVP)
The chair role's spec responsibilities (`Tracks CRUD`, `Settings (deadlines)`, `Users & roles`) are not yet implemented — the nav links were 404'ing before this polish pass hid them. Build the basics for each.
- [ ] Tracks: `GET /tracks` (Index), Create/Store, Edit/Update, Delete; cascade-warning when a paper/reviewer track would be orphaned (no enforcement — just an inline notice)
- [ ] Users: `GET /users` (Index, paginated), `PATCH /users/{user}` to change role; cannot demote the last remaining chair
- [ ] Settings: `GET /settings` (Edit), `PUT /settings` to update submission_deadline / review_window_days / max_pdf_mb; applies on the next read
- [ ] Re-add the three hidden chair nav links (`/tracks`, `/users`, `/settings`)
- [ ] Feature tests for each: chair-only access, role change rules, settings changes affect validation

## M9 — UX follow-ups
Small polish that didn't fit M8 but is worth landing once chair admin works.
- [ ] "Back" / breadcrumbs on form pages (especially submit paper, review form)
- [ ] Empty states: clear copy on every list when there are no rows (some pages already have it; sweep through the rest)
- [ ] Pagination on `papers.Index`, `reviews.Index`, `users.Index`, `workshops.Index` once the rows can grow
- [ ] Confirmation dialog for destructive actions (withdraw paper, remove venue, reject workshop) — already done in some places; sweep
- [ ] Show venue name (not just id) on the programme page when no venue is assigned
- [ ] Move "Your role is `chair`" into a small role pill in the nav header instead of plain text
- [ ] Tests for the dashboard `stats` payload shape per role

## M10 — Seed refresh (only if M2/M3 state feels stale after M5/M6/M7 land)
- [ ] Add a few papers in mixed states (under_review with one review submitted, reviewed awaiting decision, accepted with camera-ready, returned after revise) so the dashboard, reports, and printable programme don't look empty on day one
- [ ] Seed at least one workshop proposed, one accepted, one rejected
- [ ] Seed at least one venue and one session so the printable programme renders something on a fresh checkout

## Decisions
<!-- One line per assumption the agent made, e.g. "M2: keywords stored as comma-separated string." -->
- M0: This scaffold ships no register/login routes (`route:list` shows only `/`, `/up`, storage and fallback routes) — they land in M1 with roles.
- M0: Docker setup added (`Dockerfile`, `.dockerignore`, `compose.yml`, `docker/entrypoint.sh`): one self-contained container, auto-migrates on start, SQLite lives in the `ccis-storage` named volume.
- M1: Settings uses a `settings` table (single-row); deadline/window/max_pdf_mb editable via model. Dashboard shows one page with role-specific content; editor/reviewer routes enforce role with 403.
- M2: keywords stored as a comma-separated string; PaperAuthor rows are people (name/email), not user accounts — `submitted_by` is the owning account.
- M2: `DELETE /papers/{paper}` is withdraw (resource-oriented destroy); illegal transitions are rejected with a validation error.
- M2: submit confirmation is an on-demand mail notification to the corresponding author's email; PDFs stored on the `local` disk under `papers/`.
- M2: seeded papers all start `submitted` (one `withdrawn`); mixed review states arrive with M3/M4.
- M2: resolved merge-conflict markers accidentally committed into this file (kept the "verification commands pass" line).
- M3: `papers.Index` at `/papers` is role-aware — editors/chairs see every paper plus track/status filters, everyone else sees only their own (nav "Papers" points here).
- M3: assigning picks exactly 2 distinct reviewers at once for a paper with no active reviews (unique reviewer per paper); due date = assignment day + `review_window_days`; reviewers notified on demand by email with no author details. Filling an open slot after a decline lands with M4.
- M4: preferred tracks are set on `/preferences` (1–3 distinct tracks, reviewer role only) and replace the reviewer's previous choices.
- M4: accept/decline is a `reviewresponses.Store` sub-resource (`POST /reviews/{review}/response`); decline requires a reason and is allowed after accepting, but no response changes a submitted review.
- M4: "editor sees a replacement is needed" = "Needs reviewer" badge on the papers table (under_review with <2 active reviews) + the assign screen offers exactly the open slot count (1 fills a declined slot; a declined reviewer can't be re-assigned).
- M4: reviewer-facing props use `PaperBrief`/row structs with no author fields; assigned reviewers may download the PDF (`ViewPaperFile`) but never open `papers.show`.
- M4: the review form has no drafts — every save submits (scored 1–5 + recommendation required) and stays editable until `due_at`; the deadline check is `now > due_at`. Accept/decline is still allowed after the due date so the editor can free the slot.
- M4: on each submit the handler counts submitted reviews for the paper; at 2 the paper transitions `under_review → reviewed` and every editor/chair gets an on-demand `PaperReviewed` email (same pattern as M2/M3).
- M5: `models.Paper.Transition(ctx, paper, to, actor, note)` is now the single state-change entry point — it checks `CanTransition`, saves the paper, and appends a `paper_status_events` row. Withdraw / reviewer assignment / review completion / decision / resubmit / camera-ready all go through it. Illegal transitions return `validation.Errors` to the user (422 with back-redirect to the show page) rather than a 500.
- M5: editor's decision note is stored on `paper.decision_note` (visible to the author) and on the history event row; reviewer comments are aggregated into a single block in the `PaperDecision` notification, with the editor's note above — confidential comments to editor and reviewer names/emails never leave the editor.
- M5: `npm run types:check` and `npm run check` aren't available in this sandbox (no node/npm); ran them inside `node:22-alpine` via Docker.
- M6: `jobs.SendReviewReminders` is a queued job dispatched daily at 09:00 UTC via `s.Job` in `commands/schedule.go`; `docker/entrypoint.sh` starts `queue:work` and `schedule:work` beside the web server.
- M6: selection matches on UTC calendar days — the job reminds a reviewer when the due date is exactly 7 or exactly 1 day away, so a once-daily run sends each reminder exactly once (no sent-tracking table; a day the container is down just skips that reminder).
- M6: reminder emails are blind like every reviewer-facing message (paper title + due date only, never author names/emails).
- M7: the conference programme sessions live in the `program_sessions` table (renamed from `sessions` to avoid colliding with the framework's HTTP session storage); the `schedule_entries` join table references it as `program_session_id`.
- M7: the printable programme is just `/program` with `print:hidden` on the action buttons and `print:break-inside-avoid` on session cards — no PDF generation. Any logged-in user can view it; nav shows it to every role.
- Polish: `/dashboard` is now role-aware — editors/chairs land on `/dashboard/editor`, reviewers on `/dashboard/reviewer`, authors stay on `/dashboard/author`. The legacy `dashboard.author` route name still points at `/dashboard` so the existing `registrations.Store` redirect doesn't break; the explicit `/dashboard/author` URL is kept for testing.
- Polish: the shared layout renders `usePage().props.status` as a green notice if it's a non-empty string; that picks up every `inertia.Flash(r, "status", "...")` call already in the handlers without any further changes.
- Polish: chair nav links for Tracks / Users / Settings were removed because the routes don't exist yet (they'd 404). They're re-added in M8 when those pages ship.
- Polish: the generic Laravel-starter Welcome page was replaced with a CCIS landing page that explains the four audiences and notes the seeded `password`. The handler now passes `name` from `config.App.Name` so the page titles self-update if `APP_NAME` changes.
- Polish: dashboard now shows role-specific stat cards (authors see their paper counts, reviewers their review loads, editors/chairs the system-wide picture).
- v0.4.0 cleanup: every model in `models/` embeds `model.Model` so `RelationLoaded` tells "not loaded" from "no match" — relation nil-checks in the reviews handlers use it, blind-review tests accept "name": null for loaded-but-nil relations (real values still fail), and there were no `LoadMissing`/`model.Is` call sites to update.
