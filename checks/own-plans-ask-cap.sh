#!/bin/sh
# checks/own-plans-ask-cap.sh — GOAL outcome 5 (part 1): with the
# built-in brain and default rules, seeds 1 to 3 for 100 days, no tick
# has more questions with own_plans than without it, the five-a-tick
# cap holds, and nobody is asked about a plan more than once in
# three days. The sim test measures it from the decision log.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/own-plans-ask-cap.txt"; : > "$R"
go test ./internal/sim -run '^TestOwnPlansOutcome5$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestOwnPlansOutcome5' || exit 1
echo "own-plans-ask-cap: PASS"
