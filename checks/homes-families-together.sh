#!/bin/sh
# checks/homes-families-together.sh — GOAL outcome 1: over seeds 1 to 12,
# day 200, no couple lives apart, no small child lives away from a living
# parent, and at least two in three grown children without a partner who
# have a living parent live with one, counted over all villages together.
# TestHomesOutcomes12 plays the twelve villages side by side.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/homes-families-together.txt"; : > "$R"
go test ./internal/sim -run '^TestHomesOutcomes12$' -count=1 -v -timeout 20m 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestHomesOutcomes12' || exit 1
echo "homes-families-together: PASS"
