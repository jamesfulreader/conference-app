# Laravel Go rules

This project is **Laravel Go** — the Go web framework from the Laravel team (module `go.laravel.com`).
It is NOT PHP Laravel.

- Never write PHP, Blade, Eloquent, Composer or `php artisan` code. The CLI is `laravel` (or `go run .` if the CLI is missing).
- The framework is new and changes fast. Do not guess APIs from memory or from PHP Laravel.
  Before writing code for any feature:
  1. Run `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` to get the docs folder for the exact version in `go.mod`.
  2. Read `<docs>/documentation.md`, then the guide for the feature (models, migrations, validation, auth, queues, inertia, testing...).
  3. Load the matching skill from `.agents/skills/` (e.g. `database-and-models`, `auth-and-authorization`, `validation-and-input`, `inertia-frontend`, `testing-laravel-go-apps`, `queues-and-workflows`).
- Follow the conventions in `AGENTS.md`: resource-oriented handler packages, migrations registered in `migrations.All`, factories in `database/factories/`, jobs in `jobs.All`, feature tests in `tests/feature/`.
- Frontend is Inertia + React + TypeScript + Tailwind (the default stack). Put pages where `AGENTS.md` / the `inertia-frontend` skill says.
- To discover CLI commands, run `laravel list`. Do not invent flags or generator commands.

## Commands

- Migrate: `laravel migrate`
- Routes: `laravel route:list`
- Verify after every change (all must pass before you say a step is done):
  ```
  gofmt -w .
  go vet ./...
  go test ./...
  npm run types:check
  npm run check
  ```
- Single test: `go test ./tests/feature -run TestName`
- Auto-fix frontend lint/format: `npm run check:fix`

## Long-running processes

This is a Docker container project: the user runs the app with `docker compose up --build`
(see **Containerized runtime** in `AGENTS.md`; `laravel dev` on the host is the only alternative).
Never start `docker compose up`, `laravel dev`, `npm run dev*` or `laravel reverb:start` yourself —
they never exit and will block you. If you need to check something in the running app,
ask the user to look at http://127.0.0.1:8000.
