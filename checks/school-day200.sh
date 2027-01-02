#!/bin/sh
# checks/school-day200.sh — the half of GOAL outcome 1 that part 1 holds:
# with default rules and the built-in brain, somebody in at least 10 of
# the 12 villages of seeds 1 to 12 can write by day 200, because the idea
# comes at latest `school_idea_days` (40) days after the first workshop.
# Loosened from every village (T6, see checks/school-writes-by-200.sh).
# Go tests only.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestSchoolIdeaDeadline$' -count=1 -v 2>&1 | grep -q '^--- PASS: TestSchoolIdeaDeadline' || exit 1
go test ./internal/sim -run '^TestSchoolSomebodyWritesByDay200$' -count=1 -v 2>&1 | grep -q '^--- PASS: TestSchoolSomebodyWritesByDay200' || exit 1
echo "school-day200: PASS"
