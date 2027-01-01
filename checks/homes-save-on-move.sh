#!/bin/sh
# checks/homes-save-on-move.sh — GOAL outcome 9, for the new homes: a
# village saved on the day a family moves goes on exactly like one that
# was never saved, and replays. TestHomesSaveOnAMoveDay saves on the
# first move day it finds in 60 days, compares 300 ticks, and replays.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/homes-save-on-move.txt"; : > "$R"
go test ./internal/sim -run '^TestHomesSaveOnAMoveDay$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestHomesSaveOnAMoveDay' || exit 1
echo "homes-save-on-move: PASS"
