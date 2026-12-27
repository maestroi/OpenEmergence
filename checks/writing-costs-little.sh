#!/bin/sh
# checks/writing-costs-little.sh — writing outcome 3: it costs little.
# Together the 12 villages have at least 95% of the survivors they have
# with writing 0, and no village dies out (TestWritingOutcomes12/outcome3
# runs every village with the rule on and off).
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/writing-costs-little.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
go test ./internal/sim -run '^TestWritingOutcomes12/outcome3$' -count=1 -v > /tmp/opencode/writing-costs-little-test.log 2>&1 \
	|| die "outcome 3 did not pass (see /tmp/opencode/writing-costs-little-test.log)"
grep -q -- '--- PASS: TestWritingOutcomes12/outcome3' /tmp/opencode/writing-costs-little-test.log \
	|| die "outcome 3 did not report PASS"
ok "outcome 3: writing-on survivors at least 95% of writing-off, nobody dies out"
printf 'writing-costs-little.sh: PASS (all checks)\n' | tee -a "$R"
