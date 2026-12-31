#!/bin/sh
# checks/react-show.sh — GOAL outcome 6, the words behind the page:
# the panel line for what is on a person's mind ("Sad · its friend
# Per died yesterday", "Happy · … had a child today"), the `react`
# kind and `mind` line in /api/state, and the short "On your mind:"
# line the AI hears when it chooses a job or the evening.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
R="$EV/react-show.txt"; : > "$R"
go test ./internal/sim -run '^TestReactMindPanelLine$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestReactMindPanelLine' || exit 1
go test ./cmd/openemergence -run '^TestReactStateCarriesKindAndMind$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestReactStateCarriesKindAndMind' || exit 1
go test ./internal/llm -run '^TestReactModelChoice$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestReactModelChoice' || exit 1
echo "react-show: PASS"
