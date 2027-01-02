#!/bin/sh
# checks/homes-one-family.sh — GOAL outcome 2: on day 200 over seeds 1 to
# 12, at most one house in ten holds two families (a couple or a parent
# with a child). TestHomesOutcomes12 plays the twelve villages side by
# side and counts the two-family houses over all of them together.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/homes-one-family.txt"; : > "$R"
go test ./internal/sim -run '^TestHomesOutcomes12$' -count=1 -v -timeout 20m 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestHomesOutcomes12' || exit 1
echo "homes-one-family: PASS"
