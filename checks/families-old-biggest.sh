#!/bin/sh
# checks/families-old-biggest.sh — GOAL outcome 8: continuing a pre-goal
# save does not announce the biggest family at once; the families were
# already as they were when the save was made. Go tests only.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestFamiliesOldBookBiggestQuiet$' -count=1 -v 2>&1 | grep -q '^--- PASS: TestFamiliesOldBookBiggestQuiet'
