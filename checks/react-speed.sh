#!/bin/sh
# checks/react-speed.sh — GOAL outcome 9: a village of 300 days takes
# at most 5% longer with reactions than with the rule off: the share of
# the time their own code takes.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
R="$EV/react-speed.txt"; : > "$R"
go test ./internal/sim -run '^TestReactOutcome9StaysFast$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestReactOutcome9StaysFast' || exit 1
echo "react-speed: PASS"
