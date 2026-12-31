#!/bin/sh
# checks/react-prompt.sh — a reaction ask says what every other question
# says: with the years rule on, the villager's age, how long the stock
# food lasts, and the season and how long until winter; without it, the
# stock food only. TestYearsQuestions checks this over 45 days of a fake
# model (every question it hears), and the llm test pins the prompt
# itself for autumn, winter and without the rule.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
R="$EV/react-prompt.txt"; : > "$R"
go test ./internal/llm -run '^TestReactPromptTellsAgeStockAndSeason$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestReactPromptTellsAgeStockAndSeason' || exit 1
go test ./cmd/openemergence -run '^TestYearsQuestions$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestYearsQuestions' || exit 1
echo "react-prompt: PASS"
