#!/bin/sh
# checks/own-plans-speed.sh — GOAL outcome 10 (part 4): a village of
# 300 days takes at most 5% longer with own_plans on than with it
# off. TestOwnPlansStaysFast times seeds 1 to 3 over 300 days, each
# setting twice interleaved (best of two), and sums the three.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/own-plans-speed.txt"; : > "$R"
go test ./internal/sim -run '^TestOwnPlansStaysFast$' -count=1 -v -timeout 20m 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestOwnPlansStaysFast' || exit 1
echo "own-plans-speed: PASS"
