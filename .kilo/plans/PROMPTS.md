# Prompts to paste into Kilo Code

Pick the agent named in brackets from Kilo's agent picker, then paste the prompt.
Keep `laravel dev` running in your own terminal and check each milestone in the browser before moving on.
Start a **new task** in Kilo for each milestone so the context stays small.

---

### M0 — [ccis-builder]
```
Start milestone M0 in docs/BUILD_PLAN.md.
Switch the app from PostgreSQL to SQLite exactly as the bundled installation docs describe
(bootstrap/app.go driver + import, go mod tidy, DATABASE_URL=sqlite:storage/database.sqlite in .env).
Run laravel migrate and all verification commands. Make sure storage/database.sqlite is gitignored.
Then initialise git if needed and commit. Tell me what to check in the browser.
```

### M1 — [ccis-planner] then [ccis-builder]
Planner:
```
Plan milestone M1 (roles, tracks, settings, role dashboards, seed data) against the current code.
```
Builder:
```
Build milestone M1 following the plan in docs/BUILD_PLAN.md. One slice at a time, verify, tick, commit.
Tell me which seeded accounts to log in with.
```

### M2 — [ccis-planner] then [ccis-builder]
```
Plan milestone M2 (author submits a paper with co-authors and a PDF).
```
```
Build milestone M2 following docs/BUILD_PLAN.md. Business rule 1 and rule 9 must be enforced server-side and tested.
```

### M3 — [ccis-planner] then [ccis-builder]
```
Plan milestone M3 (editor assigns two reviewers).
```
```
Build milestone M3. Enforce exactly 2 reviewers, max 4 active reviews per reviewer, and no conflict of interest. Test each rule.
```

### M4 — [ccis-planner] then [ccis-builder]
```
Plan milestone M4 (reviewer accepts/declines and submits reviews, blind review).
```
```
Build milestone M4. Blind review is critical: reviewer Inertia props and downloads must not expose author names, emails or affiliations.
```

### M4 check — [ccis-tester]
```
Write tests that prove blind review holds on every reviewer route, and that a reviewer can't see papers not assigned to them.
```

### M5 — [ccis-planner] then [ccis-builder]
```
Plan milestone M5 (decisions, revise/resubmit, camera-ready, status history) using the state machine in docs/ccis-spec.md.
```
```
Build milestone M5. All status changes must go through one transition function; illegal transitions must fail and be tested.
```

### M6 — [ccis-builder]
```
Build milestone M6: review reminders 7 days and 1 day before due. Read the queues-and-workflows skill and docs first and use whatever scheduling mechanism Laravel Go provides. Test the selection logic with fixed dates.
```

### M7 — [ccis-planner]
```
Suggest the smallest version of the M7 schedule feature (venues, sessions, program page) and plan it.
```

---

## Handy one-liners

- **It wrote PHP or used artisan:** `Stop — this is Laravel Go (Go), not PHP Laravel. Re-read .kilo/rules/01-laravel-go.md and the bundled docs, then redo that step in Go.`
- **Something's broken:** `Here's the error from my terminal/browser: <paste>. Find the cause, fix it, run the verification commands.`
- **Review before moving on:** `[ccis-tester] Review milestone M<n> against docs/ccis-spec.md and write tests for any rule that isn't covered.`
- **Reset data:** `Delete storage/database.sqlite, run laravel migrate, and reseed.`
