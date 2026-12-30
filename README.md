# CCIS — Conference Coordinator Information System

CCIS is a web app for the **International Conference on Green IS** that tracks every paper from submission to the conference programme, enforces the review rules, and sends the reminders that a busy programme chair would otherwise forget.

Today the conference handles papers, reviews and the schedule by email and spreadsheets — and things get missed. CCIS replaces that with a single system built around four roles:

| Role | What they do |
|---|---|
| **Author** | Submits a paper (with co-authors), tracks its status, revises it when returned, uploads the camera-ready version, withdraws it. |
| **Reviewer** | Picks 1–3 preferred tracks, accepts or declines assignments, writes and updates reviews before the due date — **never sees author details** so reviews stay blind. |
| **Editor** | Filters every paper by track and status, assigns two reviewers, reads reviews, records the accept / reject / revise decision. |
| **Chair** | Everything an editor does, plus manages tracks, conference settings (submission deadline, review window, max PDF size), user roles, the programme schedule, and workshop proposals. |

## What it does

The MVP walks a paper through this life cycle (states and transitions are stored in one place — `models.Paper.CanTransition` — so every status change goes through the same gate):

```
submitted ──assign 2 reviewers──▶ under_review ──both reviews submitted──▶ reviewed
reviewed ──editor: accept──▶ accepted ──author uploads final PDF──▶ camera_ready
reviewed ──editor: reject──▶ rejected (final)
reviewed ──editor: revise──▶ returned ──author resubmits──▶ submitted
any active state  ──author withdraws──▶ withdrawn (final)
```

Business rules the system enforces (not just the UI):

1. Submissions are PDF only, ≤ `max_pdf_mb`, before the deadline, with title + abstract + track + at least one author and exactly one corresponding author.
2. Every paper gets **exactly 2** reviewers; every reviewer has **at most 4** active reviews.
3. A reviewer can never review a paper they submitted or co-authored (matched on email). Reviewers whose preferred tracks include the paper's track are preferred.
4. Review due dates are `assignment_date + review_window_days` (21 by default).
5. **Blind review** is enforced in the handler and the Inertia props — reviewer responses never include author names, emails or affiliations. This is covered by tests.
6. When a reviewer declines, the editor sees the paper needs a replacement reviewer.
7. A review can be updated until its due date. When both active reviews are submitted, the paper moves to `reviewed` and editors are notified.
8. Background reminders: one week and one day before each review's due date (a queued job, dispatched daily by the scheduler — see `jobs.SendReviewReminders` and `commands/schedule.go`).
9. Authors only ever see their own papers; reviewers only see papers assigned to them. Policies (`models.ViewPaper`, `models.ViewReview`, …) gate access.
10. Authors see `comments_to_author` and the recommendation, never the confidential comments to the editor and never reviewer identities.

## Features already shipped

The build log in [`docs/BUILD_PLAN.md`](docs/BUILD_PLAN.md) walks every milestone; here's the high level:

- **M0–M1** scaffold + roles + tracks + settings + role-based nav
- **M2** paper submission (with co-author rows, PDF upload, validation per business rule 1)
- **M3** reviewer assignment (exactly 2 reviewers, ≤4 active per reviewer, no conflicts)
- **M4** reviews (accept/decline, blind review form, due-date enforcement, paper → `reviewed` once both reviews are in)
- **M5** editor decisions and the rest of the life cycle (resubmission, camera-ready, withdraw) through a single `Transition` function
- **M6** background reminders (daily 09:00 UTC job, runs `queue:work` + `schedule:work` in the container)
- **M7** stretch — programme schedule (venues, sessions, accepted-paper assignment, printable programme), workshops (proposals + capacity-bounded enrolment), reports (counts by track/status, acceptance rate, reviewer workload)
- **Polish** — flash status messages, role-aware `/dashboard` with stat cards, branded landing page, Inertia `<Link>` navigation

The product spec is the source of truth: [`docs/ccis-spec.md`](docs/ccis-spec.md).

## Run it

The app ships as a single self-contained Docker container (Go binary + built frontend + SQLite). Start it with:

```sh
docker compose up --build
```

It listens on http://127.0.0.1:8000 (override the host port with `CCIS_PORT`). State lives in the `ccis-storage` named volume — `docker compose down -v` wipes it.

If you prefer running it directly:

```sh
laravel migrate
laravel db:seed
laravel dev
```

Mail uses the log mailer — check `docker compose logs -f app` instead of an inbox.

## Seeded accounts

All seeded accounts use the password `password`.

| Email | Role |
|---|---|
| `chair@ccis.test` | Chair |
| `editor1@ccis.test`, `editor2@ccis.test` | Editor |
| 8 reviewers (random `…@example.com` from the factory) | Reviewer |
| 6 authors (random `…@example.com` from the factory) | Author |

The seeder also creates the four spec tracks ("Green Data Centres", "Sustainable Software", "Smart Cities", "IS Education"), the settings row, and ten sample papers (all `submitted` except one `withdrawn`). The seeder lives in `database/seeders/seeders.go` — the dashboard and reports stay quieter than a real conference, which is fine for the throwaway demo state.

## Stack

- [Laravel for Go](https://laravel.com/go) — the Go web framework, **not** PHP Laravel
- Inertia v3 + React + TypeScript + Tailwind CSS v4
- SQLite for local dev
- Log mailer (notifications show up in `docker compose logs -f app`)
- `queue:work` and `schedule:work` run inside the container

## Layout

- `bootstrap/app.go` — application options, middleware, migrations, seeders, jobs, commands, schedule, services
- `routes/` — route definitions (`web.go`, `api.go`, `channels.go`)
- `handlers/` — request handler packages, one per resource (papers, reviews, scheduleentries, workshops, …)
- `models/` — database models, policies, and status enums (one file per resource)
- `database/migrations/` — forward-only migrations, registered in `database/migrations/migrations.go`
- `database/factories/` — model factories for tests and the seeder
- `database/seeders/` — initial seed data
- `jobs/` — queued jobs (review reminders)
- `commands/` — console commands + the scheduler entrypoint
- `notifications/` — on-demand mail/notification templates
- `resources/js/pages/` — Inertia React page components
- `resources/js/shared/` — shared layout (`AppLayout.tsx`) and types
- `tests/feature/` — HTTP feature tests using `tests.New(t)`

## Verify before you commit

```sh
gofmt -w .
go vet ./...
go test ./...
npm run types:check
npm run check
```

`npm run types:check` and `npm run check` need Node — they run fine inside `node:22-alpine` via Docker if Node isn't installed locally.
