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
- [ ] Schedule: venues, sessions, assign accepted papers, printable program
- [ ] Workshops: proposals, selection, attendee enrolment with capacity
- [ ] Reports: counts by track/status, acceptance rate, reviewer workload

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
