#!/bin/sh
# checks/writing-old-game.sh — writing outcome 6: old villages stay the
# same. `openemergence run -seed 1 -ticks 14400` with writing 0 ends in
# state 541ee5b53c112974 (TestWritingOffGoldenHash); a save from before
# the rule loads with it off, and switching it on makes it work from
# then on (TestWritingOldSaveLoadsOffAndSwitchesOn).
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/writing-old-game.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
go test ./internal/sim -run '^TestWritingOffGoldenHash$' -count=1 -v > /tmp/opencode/writing-old-game-golden.log 2>&1 \
	|| die "the writing-off golden hash did not pass (see /tmp/opencode/writing-old-game-golden.log)"
grep -q '^--- PASS: TestWritingOffGoldenHash' /tmp/opencode/writing-old-game-golden.log \
	|| die "the writing-off golden hash did not report PASS"
ok "outcome 6: writing-off seed 1, 14400 ticks ends in 541ee5b53c112974"
go test ./internal/sim -run '^TestWritingOldSaveLoadsOffAndSwitchesOn$' -count=1 -v > /tmp/opencode/writing-old-game-save.log 2>&1 \
	|| die "the old-save switch-on test did not pass (see /tmp/opencode/writing-old-game-save.log)"
grep -q '^--- PASS: TestWritingOldSaveLoadsOffAndSwitchesOn' /tmp/opencode/writing-old-game-save.log \
	|| die "the old-save switch-on test did not report PASS"
ok "outcome 6: a save from before the rule loads with writing off and switches on"
printf 'writing-old-game.sh: PASS (all checks)\n' | tee -a "$R"
