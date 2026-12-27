#!/bin/sh
# checks/writing-save-replay.sh — writing outcome 7: save, load and
# replay are exact, also in the middle of writing or reading and with
# a burning archive (TestWritingSaveMidBook, TestWritingSaveBurningArchive).
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/writing-save-replay.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
go test ./internal/sim -run '^TestWritingSaveMidBook$' -count=1 -v > /tmp/opencode/writing-save-midbook.log 2>&1 \
	|| die "the mid-book save test did not pass (see /tmp/opencode/writing-save-midbook.log)"
grep -q '^--- PASS: TestWritingSaveMidBook' /tmp/opencode/writing-save-midbook.log \
	|| die "the mid-book save test did not report PASS"
ok "outcome 7: save mid-book, load and replay are exact"
go test ./internal/sim -run '^TestWritingSaveBurningArchive$' -count=1 -v > /tmp/opencode/writing-save-burning.log 2>&1 \
	|| die "the burning-archive save test did not pass (see /tmp/opencode/writing-save-burning.log)"
grep -q '^--- PASS: TestWritingSaveBurningArchive' /tmp/opencode/writing-save-burning.log \
	|| die "the burning-archive save test did not report PASS"
ok "outcome 7: a burning archive saves, loads and replays exactly"
printf 'writing-save-replay.sh: PASS (all checks)\n' | tee -a "$R"
