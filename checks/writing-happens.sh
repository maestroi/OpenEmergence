#!/bin/sh
# checks/writing-happens.sh — writing outcome 1: it happens by itself.
# Seeds 1-12, 400 days, stub brain, default rules: at least 11 villages
# stand with an archive on some day and at least 10 end with four books
# or more (TestWritingOutcomes12/outcome1).
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/writing-happens.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
go test ./internal/sim -run '^TestWritingOutcomes12/outcome1$' -count=1 -v > /tmp/opencode/writing-happens-test.log 2>&1 \
	|| die "outcome 1 did not pass (see /tmp/opencode/writing-happens-test.log)"
grep -q -- '--- PASS: TestWritingOutcomes12/outcome1' /tmp/opencode/writing-happens-test.log \
	|| die "outcome 1 did not report PASS"
ok "outcome 1: at least 11 archives, at least 10 with four books or more"
printf 'writing-happens.sh: PASS (all checks)\n' | tee -a "$R"
