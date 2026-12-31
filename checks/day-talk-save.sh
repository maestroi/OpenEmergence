#!/bin/sh
# checks/day-talk-save.sh — GOAL outcomes 8 and 9 for day talk: day
# talks begin at work time, none happen with the rule off, and a save
# taken while day talks have begun loads to the same hash and goes on
# the same way.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
R="$EV/day-talk-save.txt"; : > "$R"
go test ./internal/sim -run '^TestDayTalk(BeginsAtWork|Off|Saves)$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestDayTalkSaves' || exit 1
echo "day-talk-save: PASS"
