#!/bin/sh
# checks/react-outcomes.sh — GOAL outcomes 3 and 4: the twelve villages
# (seeds 1 to 12, built-in brain, default rules, map 64) for 300 days
# side by side. At least 90% of births, deaths and fires with somebody
# close and free get a visitor, 30–80% of those asked go, and with
# reactions on the villages keep at least 95% of the people and food
# in store of the run without, with at most 5 more starved deaths.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/react-outcomes.txt"; : > "$R"
go test ./internal/sim -run '^TestReactFeedLine$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestReactFeedLine' || exit 1
go test ./internal/sim -run '^TestReactOutcomes12$' -count=1 -v 2>&1 | tee -a "$R" > /tmp/opencode/react-outcomes.out
grep -q '^    --- PASS: TestReactOutcomes12/outcome3' /tmp/opencode/react-outcomes.out || exit 1
grep -q '^    --- PASS: TestReactOutcomes12/outcome4' /tmp/opencode/react-outcomes.out || exit 1
echo "react-outcomes: PASS"
