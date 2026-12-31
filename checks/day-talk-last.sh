#!/bin/sh
# checks/day-talk-last.sh — a day talk lasts day_talk_ticks ticks in
# /api/state (via Talks()), not the evening talkPause: a day talk is
# noted once when it begins, so it must expire by its own length.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
R="$EV/day-talk-last.txt"; : > "$R"
go test ./internal/sim -run '^TestDayTalkLastsOnlyRuleTicks$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestDayTalkLastsOnlyRuleTicks' || exit 1
echo "day-talk-last: PASS"
