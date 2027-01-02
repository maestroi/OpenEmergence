#!/bin/sh
# checks/homes-stay-fast.sh — GOAL outcome 10, for the new homes:
# TestHomesStayFast plays 300 days of a village that reaches 60 people;
# housing may take at most a tenth of the processor time.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/homes-stay-fast.txt"; : > "$R"
go test ./internal/sim -run '^TestHomesStayFast$' -count=1 -v -timeout 20m 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestHomesStayFast' || exit 1
echo "homes-stay-fast: PASS"
