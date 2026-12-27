#!/bin/sh
# checks/writing-life-author.sh — a life story names the book's actual
# author (not a villager index, not "somebody the village has
# forgotten") and says what a book is about as the work itself, in the
# life story and on the page's book list wording.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/writing-life-author.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
go test ./internal/sim -run '^TestWritingLearnedNamesTheAuthor$|^TestWritingSubjectLabels$' -count=1 -v > /tmp/opencode/writing-life-sim.log 2>&1 \
	|| die "the sim life/author tests did not pass (see /tmp/opencode/writing-life-sim.log)"
grep -q '^--- PASS: TestWritingLearnedNamesTheAuthor' /tmp/opencode/writing-life-sim.log \
	&& grep -q '^--- PASS: TestWritingSubjectLabels' /tmp/opencode/writing-life-sim.log \
	|| die "the sim life/author tests did not both report PASS"
ok "life story keeps the book's author by name; every subject reads as the work"
go test ./cmd/openemergence -run '^TestLifeBookWords$' -count=1 -v > /tmp/opencode/writing-life-cmd.log 2>&1 \
	|| die "TestLifeBookWords did not pass (see /tmp/opencode/writing-life-cmd.log)"
grep -q '^--- PASS: TestLifeBookWords' /tmp/opencode/writing-life-cmd.log \
	|| die "TestLifeBookWords did not report PASS"
ok "the life-story wording names the author and the work"
printf 'writing-life-author.sh: PASS (all checks)\n' | tee -a "$R"
