# CCIS — Conference Coordinator Information System (product spec)

A web app for the International Conference on Green IS. Today papers, reviews and the schedule are
handled by email and spreadsheets, and things get missed. CCIS tracks every paper from submission to
the conference program, enforces the review rules and sends the reminders.

## Roles (one `users` table, a `role` column)

| Role | Can do |
|---|---|
| `author` | Submit a paper (with co-authors), see own papers and their status, revise a returned paper, upload camera-ready version, withdraw a paper |
| `reviewer` | Set 1–3 preferred tracks, see assigned papers **without author details**, accept/decline an assignment (with conflict of interest), submit and update a review before the due date |
| `editor` | See all papers by track and status, assign reviewers, see reviews, record a decision (accept / reject / revise) |
| `chair` | Everything an editor can do, plus manage tracks and conference settings (deadlines), and (stretch) the schedule and workshops |

New sign-ups get `author`. A chair can change anyone's role.

## Core entities (MVP)

- **User** — name, email, password (built-in auth), role, affiliation.
- **Track** — name, description. e.g. "Green Data Centres", "Sustainable Software", "Smart Cities", "IS Education".
- **ReviewerTrack** — reviewer ↔ track (each reviewer prefers 1–3 tracks).
- **Paper** — title, abstract, keywords, track, submitted_by (user), file_path (PDF), camera_ready_path, status, decision_note, submitted_at.
- **PaperAuthor** — paper, name, email, affiliation, is_corresponding, position. A paper has 1+ authors.
- **Review** — paper, reviewer, status (`assigned`, `accepted`, `declined`, `submitted`), due_at,
  scores 1–5 for originality / technical quality / relevance / presentation, recommendation
  (`accept`, `revise`, `reject`), comments_to_author, confidential_comments_to_editor, decline_reason, submitted_at.
- **Setting** (or a config struct) — submission_deadline, review_window_days (21), max_pdf_mb (10).

Multiplicities: Author 1..* writes 1..* Paper · Paper 1 — 0..2 active Review · Reviewer 1 — 0..4 active Review ·
Paper 0..* — 1 Track · Reviewer 0..* — 1..3 Track.

## Paper life cycle (state machine)

```
submitted ──assign 2 reviewers──▶ under_review ──both reviews submitted──▶ reviewed
reviewed ──editor: accept──▶ accepted ──author uploads final PDF──▶ camera_ready
reviewed ──editor: reject──▶ rejected (final)
reviewed ──editor: revise──▶ returned ──author resubmits──▶ submitted
any active state (submitted, under_review, reviewed, returned, accepted) ──author withdraws──▶ withdrawn (final)
```

Store status as a string column. Put allowed transitions in ONE place (e.g. a `CanTransition(from, to)` func
or a method per transition on the model) and reject anything else with a validation error.
Every transition that involves the author sends them a notification (email to the corresponding author).

## Business rules

1. Submissions: PDF only, ≤ max_pdf_mb, before submission_deadline, title + abstract + track + at least one author required, exactly one corresponding author.
2. Each paper gets **exactly 2** reviewers. A reviewer has **at most 4** active reviews (assigned/accepted/submitted).
3. A reviewer can't review a paper they submitted or co-authored (match on email). Prefer reviewers whose tracks include the paper's track.
4. Review due date = assignment date + review_window_days (21).
5. **Blind review**: reviewer pages and responses never include author names, emails or affiliations. Enforce this in the handler/props, not just the UI — and test it.
6. If a reviewer declines, the assignment is marked declined and the editor sees the paper needs a replacement reviewer.
7. A review can be updated until its due date. When both active reviews are submitted, the paper moves to `reviewed` and editors are notified.
8. Reminders: one week and one day before due_at, email each reviewer whose review is not submitted (scheduled/background job).
9. Authors only ever see their own papers. Reviewers only see papers assigned to them. Use policies (`auth.Ability` / `auth.Authorize`) for this.
10. Authors see `comments_to_author` and the recommendation, never `confidential_comments_to_editor` or reviewer identities.

## Screens (MVP)

- **Everyone:** login/register (built-in), dashboard that differs by role.
- **Author:** My papers (status badges) · Submit paper (form + co-author rows + PDF) · Paper detail (status history, decision, reviewer comments once decided) · Revise / Upload camera-ready / Withdraw buttons when allowed.
- **Reviewer:** My tracks · Assigned papers (title, abstract, track, due date, download PDF) · Accept/decline · Review form.
- **Editor/Chair:** Papers table filtered by track and status · Paper detail with reviews · Assign reviewers (shows each reviewer's load and tracks) · Decision form.
- **Chair:** Tracks CRUD · Settings (deadlines) · Users & roles.

## Stretch (only after MVP works)

- Schedule: Venue, Session (track, venue, start/end), ScheduleEntry (accepted paper → session). Printable program page.
- Workshops: proposals, chair selects, attendees enrol up to max capacity.
- Reports: papers per track/status, acceptance rate, reviewer workload.

## Seed data (local dev only)

1 chair (`chair@ccis.test`), 2 editors, 8 reviewers spread over 4 tracks, 6 authors, ~15 papers in mixed
states with matching reviews. Password `password` for all seeded accounts. Use the model factories.
