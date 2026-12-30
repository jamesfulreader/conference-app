#!/bin/sh
set -e

# SQLite, single container: migrate on every start (idempotent).
./app migrate --force

# Background work (M6): a queue worker runs queued jobs (including the
# notifications the scheduler pushes), and the scheduler dispatches the daily
# review reminders. Both log to the container's stdout.
./app queue:work &
./app schedule:work &

exec "$@"
