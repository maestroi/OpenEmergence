#!/bin/sh
# checks/own-plans-work-out.sh — GOAL outcome 2 (part 4): with the
# built-in brain, default rules, map 64, seeds 1 to 12 for 200 days,
# of the plans that ended 40% to 85% were reached over the twelve
# villages together, and each kind was reached at least once in at
# least 8 of them. TestOwnPlansOutcomes12/outcome2 plays the villages
# side by side.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/own-plans-work-out.txt"; : > "$R"
go test ./internal/sim -run '^TestOwnPlansOutcomes12$/^outcome2$' -count=1 -v -timeout 20m 2>&1 | tee -a "$R" | grep -q '^    --- PASS: TestOwnPlansOutcomes12/outcome2' || exit 1
echo "own-plans-work-out: PASS"
