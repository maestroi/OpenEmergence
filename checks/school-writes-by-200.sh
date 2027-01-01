#!/bin/sh
# checks/school-writes-by-200.sh — the school goal's outcome 1, the half
# part 1 (families' own houses) must hold: with default rules and the
# built-in brain, somebody in every village of seeds 1 to 12 can write
# by day 200. TestSchoolSomebodyWritesByDay200 plays the twelve villages
# side by side; TestSchoolOutcomes12/outcome1 pins the same deadline,
# with at least 11 schools by day 250, over 400 days.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/school-writes-by-200.txt"; : > "$R"
go test ./internal/sim -run '^TestSchoolSomebodyWritesByDay200$' -count=1 -v -timeout 20m 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestSchoolSomebodyWritesByDay200' || exit 1
go test ./internal/sim -run '^TestSchoolOutcomes12$/outcome1' -count=1 -v -timeout 20m 2>&1 | tee -a "$R" | grep -q '^    --- PASS: TestSchoolOutcomes12/outcome1' || exit 1
echo "school-writes-by-200: PASS"
