#!/bin/sh
# checks/react-asks.sh — GOAL outcome 5: the AI is not flooded. No tick
# has more questions with reactions than without (the five-a-tick
# spread cap holds), and a job choice is asked before a reaction due
# at the same time.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
R="$EV/react-asks.txt"; : > "$R"
go test ./internal/sim -run '^TestReactJobBeforeReaction$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestReactJobBeforeReaction' || exit 1
go test ./internal/sim -run '^TestReactOutcome5NoMoreQuestions$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestReactOutcome5NoMoreQuestions' || exit 1
echo "react-asks: PASS"
