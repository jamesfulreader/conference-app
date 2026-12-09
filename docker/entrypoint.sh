#!/bin/sh
set -e

# SQLite, single container: migrate on every start (idempotent).
./app migrate --force

exec "$@"
