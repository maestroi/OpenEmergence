#!/bin/sh
# checks/own-plans-matter.sh — GOAL outcome 3 (part 4): with the
# built-in brain, default rules, map 64, seeds 1 to 12 for 200 days,
# people with a trade plan do that work on at least half as many more
# days than the same people on the same days with the rule off, and
# no "live near" plan is called reached while the homes are more than
# own_plans_near (6) squares apart.
# TestOwnPlansOutcomes12/outcome3 plays the villages side by side.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/own-plans-matter.txt"; : > "$R"
go test ./internal/sim -run '^TestOwnPlansOutcomes12$/^outcome3$' -count=1 -v -timeout 20m 2>&1 | tee -a "$R" | grep -q '^    --- PASS: TestOwnPlansOutcomes12/outcome3' || exit 1
echo "own-plans-matter: PASS"
