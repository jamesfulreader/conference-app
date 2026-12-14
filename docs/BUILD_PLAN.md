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
- [ ] Reviewer sets 1–3 preferred tracks
- [ ] Assigned papers list + PDF download — **no author data in props** (blind review)
- [ ] Accept / decline (with reason / conflict of interest); editor sees a replacement is needed
- [ ] Review form (scores, recommendation, comments to author, confidential comments); update until due date
- [ ] When both reviews submitted → `reviewed`; editors notified
- [ ] Feature tests, including one that asserts author names/emails are absent from reviewer responses

## M5 — Decisions and the rest of the life cycle
- [ ] Editor decision: accept / reject / revise with note → author notified with comments_to_author only
- [ ] `returned → submitted` via resubmission (new PDF)
- [ ] `accepted → camera_ready` via final PDF upload
- [ ] All transitions go through the single transition function; illegal ones rejected and tested
- [ ] Status history shown on paper detail

## M6 — Reminders
- [ ] Background job that emails reviewers with outstanding reviews 7 days and 1 day before due (use the queues/scheduling approach from the docs)
- [ ] Test the job's selection logic with fixed dates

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
