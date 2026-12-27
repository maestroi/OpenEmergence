#!/bin/sh
# checks/writing-fire.sh — writing outcome 4: fire takes it. When the
# archive burns down its books are gone, the feed says so, and a village
# where somebody can still write builds a new one and writes again
# (TestWritingArchiveBurnsAndRebuilds).
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/writing-fire.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
go test ./internal/sim -run '^TestWritingArchiveBurnsAndRebuilds$' -count=1 -v > /tmp/opencode/writing-fire-test.log 2>&1 \
	|| die "outcome 4 did not pass (see /tmp/opencode/writing-fire-test.log)"
grep -q '^--- PASS: TestWritingArchiveBurnsAndRebuilds' /tmp/opencode/writing-fire-test.log \
	|| die "outcome 4 did not report PASS"
ok "outcome 4: archive burns with its books, a new one is built and writes again"
printf 'writing-fire.sh: PASS (all checks)\n' | tee -a "$R"
