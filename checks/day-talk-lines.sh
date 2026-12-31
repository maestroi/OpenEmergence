#!/bin/sh
# checks/day-talk-lines.sh — GOAL outcome 2, first half: a day
# conversation never says it is evening or that the work is done, and
# the built-in and AI lines fit the work, the weather and the hour.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
R="$EV/day-talk-lines.txt"; : > "$R"
go test ./internal/llm -run '^TestDayTalk(LinesAreDay|PromptIsDay|SubjectsAreDay)$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestDayTalkLinesAreDay' || exit 1
echo "day-talk-lines: PASS"
