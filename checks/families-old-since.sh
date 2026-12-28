#!/bin/sh
# checks/families-old-since.sh — GOAL outcome 8: a book replayed from a
# pre-goal save begins each family when it began, not when the save was
# loaded (no family starts on the load day and dies out before it).
# Go tests only.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestFamiliesOldBookSince$' -count=1 -v 2>&1 | grep -q '^--- PASS: TestFamiliesOldBookSince'
