#!/usr/bin/env sh
# One-time setup: creates the database and the book table.
# Safe to run multiple times (idempotent).
#
# Assumes a local PostgreSQL with trust/peer auth for your default role —
# no password handling. The app connects as role "b" by default (-dbuser flag).
set -e

createdb libfinale 2>/dev/null || echo "Database 'libfinale' already exists, skipping."

psql -d libfinale -v ON_ERROR_STOP=1 <<'SQL'
CREATE TABLE IF NOT EXISTS book (
    title       TEXT,
    description TEXT,
    author      TEXT,
    year        INT
);
SQL

echo "Setup done. Start the server with: go run ./cmd/web"
