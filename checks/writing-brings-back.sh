#!/bin/sh
# checks/writing-brings-back.sh — writing outcome 2: it brings things back.
# Over seeds 1-12, 400 days, at least 6 lost subjects are learned again
# from a book, each within 10 days of the loss (TestWritingOutcomes12/outcome2).
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/writing-brings-back.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
go test ./internal/sim -run '^TestWritingOutcomes12/outcome2$' -count=1 -v > /tmp/opencode/writing-brings-back-test.log 2>&1 \
	|| die "outcome 2 did not pass (see /tmp/opencode/writing-brings-back-test.log)"
grep -q -- '--- PASS: TestWritingOutcomes12/outcome2' /tmp/opencode/writing-brings-back-test.log \
	|| die "outcome 2 did not report PASS"
ok "outcome 2: at least 6 lost subjects learned again from a book within 10 days"
printf 'writing-brings-back.sh: PASS (all checks)\n' | tee -a "$R"
