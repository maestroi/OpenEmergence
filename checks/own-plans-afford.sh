#!/bin/sh
# checks/own-plans-afford.sh — GOAL outcome 4 (part 4): with the
# built-in brain, default rules, map 64, seeds 1 to 12 for 200 days,
# with own_plans on the twelve villages together have at least 95%
# of the people (at the end and summed over the days) and of the
# food in store (summed over the days) they have with it off, and at
# most 5 more people starve in all twelve together.
# TestOwnPlansOutcomes12/outcome4 plays the villages side by side.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/own-plans-afford.txt"; : > "$R"
go test ./internal/sim -run '^TestOwnPlansOutcomes12$/^outcome4$' -count=1 -v -timeout 20m 2>&1 | tee -a "$R" | grep -q '^    --- PASS: TestOwnPlansOutcomes12/outcome4' || exit 1
echo "own-plans-afford: PASS"
