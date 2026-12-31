#!/bin/sh
# checks/day-talk-twelve.sh — GOAL outcome 1: the twelve villages (seeds 1
# to 12, built-in brain, default rules, map 64) for 200 days each. Every
# village averages at least 20 day conversations between 08:00 and 17:00
# and more than half of its grown-ups talk by day on an average day.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
R="$EV/day-talk-twelve.txt"; : > "$R"
go test ./internal/sim -run '^TestDayTalkTwelve$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestDayTalkTwelve' || exit 1
echo "day-talk-twelve: PASS"
