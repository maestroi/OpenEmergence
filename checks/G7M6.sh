#!/bin/sh
# checks/G7M6.sh — goal-7 M6 yardstick: first things first (ACCEPTANCE M6).
# Tool-making never takes wood or stone an open building site, a missing house
# or a missing storehouse is waiting for, and nobody makes tools while there
# is less than 2 days of food in store. Pinned by the milestone's own
# instrumented prepared-world test, gated on a literal '^--- PASS' line so the
# check cannot pass vacuously on "no tests to run". Red until M6 closes.
# Headless, stub only; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G7M6.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G7M6.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
W=/tmp/opencode

go test ./internal/sim -run 'TestG7M6FirstThingsFirst$' -count=1 -v \
	> "$W/oe-g7m6.log" 2>&1
grep -q '^--- PASS' "$W/oe-g7m6.log" \
	|| { tail -5 "$W/oe-g7m6.log" | tee -a "$R"; die "the workshop-starts-vs-site-needs-and-food-stock ordering does not pass (ACCEPTANCE M6: first things first)"; }
ok "tool-making yields to open building sites, missing houses/storehouses and under 2 days of food (TestG7M6FirstThingsFirst)"

printf 'G7M6.sh: PASS (all checks)\n' | tee -a "$R"