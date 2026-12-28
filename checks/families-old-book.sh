#!/bin/sh
# checks/families-old-book.sh — GOAL outcome 8, long books: a save from
# before family names whose book runs to 50 or 100 days loads with many
# families again (founders start separate, couples take one name,
# children take their parents'), not one name for the whole village.
# Go tests only.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestFamiliesOldBookLong$' -count=1 -v 2>&1 | grep -q '^--- PASS: TestFamiliesOldBookLong'
