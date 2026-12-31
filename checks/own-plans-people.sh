#!/bin/sh
# checks/own-plans-people.sh — GOAL outcome 1 (part 4): with the
# built-in brain, default rules, map 64, seeds 1 to 12 for 200 days,
# on an average day between 30% and 80% of the grown-ups in every
# village hold a plan, and each of the four kinds makes up at least
# 10% of the plans begun over the twelve villages.
# TestOwnPlansOutcomes12/outcome1 plays the villages side by side.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/own-plans-people.txt"; : > "$R"
go test ./internal/sim -run '^TestOwnPlansOutcomes12$/^outcome1$' -count=1 -v -timeout 20m 2>&1 | tee -a "$R" | grep -q '^    --- PASS: TestOwnPlansOutcomes12/outcome1' || exit 1
echo "own-plans-people: PASS"
