#!/bin/sh
# checks/react-mind.sh — GOAL outcome 2, second half: a birth, death or
# fire stays on a person's mind for three days and day conversations
# come back to it first (the panel line is part 3).
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
R="$EV/react-mind.txt"; : > "$R"
go test ./internal/sim -run '^TestReact(MindLeadsTalk|AffectedKeepItOnMind)$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestReactMindLeadsTalk' || exit 1
grep -q '^--- PASS: TestReactAffectedKeepItOnMind' "$R" || exit 1
go test ./internal/llm -run '^TestDayTalkMindComesFirst$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestDayTalkMindComesFirst' || exit 1
echo "react-mind: PASS"
