# Working style (vibe-coding a throwaway app)

- This is a learning/throwaway project. Prefer simple, working, readable code over clever abstractions.
  No extra services, no new dependencies unless the feature truly needs one (ask first).
- Work through `docs/BUILD_PLAN.md` one milestone at a time. Do not start the next milestone until the user says so.
- Build in vertical slices: migration → model → factory → validation/handler → route → React page → feature test.
- After each slice passes the verification commands, tick its box in `docs/BUILD_PLAN.md` and commit:
  `git add -A && git commit -m "<milestone>: <what changed>"`
- When the spec is unclear, choose the simplest reasonable reading, keep going, and record it under
  **Decisions** at the bottom of `docs/BUILD_PLAN.md` (one line each).
- Database is SQLite. On the host it is `storage/database.sqlite` (reset: delete the file, `laravel migrate`, `laravel db:seed`).
  In Docker it lives in the `ccis-storage` volume (reset: `docker compose exec app ./app migrate:fresh && docker compose exec app ./app db:seed`, or `docker compose down -v` to wipe everything).
- Never commit `.env`. Never print or change `APP_KEY`.
- Email: in local dev use whatever log/local mail driver the docs describe, so notifications show in the log, not real inboxes.
- Keep the UI plain: Tailwind defaults, one layout with a nav that changes by role. Function over polish.
- At the end of each answer, give: what changed, how to try it in the browser, and what the next step is.
