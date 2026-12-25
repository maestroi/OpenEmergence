#!/bin/sh
# checks/G7M4.sh — goal-7 M4 yardstick: tools make work faster (ACCEPTANCE M4).
# A worker with a tool finishes the same work in fewer ticks than one without,
# for farming, chopping, quarrying and building. Pinned by the milestone's own
# prepared-world comparison test, gated on a literal '^--- PASS' line so the
# check cannot pass vacuously on "no tests to run". Red until M4 closes.
# Headless, stub only; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G7M4.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G7M4.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
W=/tmp/opencode

go test ./internal/sim -run 'TestG7M4ToolsMakeWorkFaster$' -count=1 -v \
	> "$W/oe-g7m4.log" 2>&1
grep -q '^--- PASS' "$W/oe-g7m4.log" \
	|| { tail -5 "$W/oe-g7m4.log" | tee -a "$R"; die "the four-job with/without-tool tick comparison does not pass (ACCEPTANCE M4: tools make work faster)"; }
ok "a worker with a tool finishes farming, chopping, quarrying and building in fewer ticks than one without (TestG7M4ToolsMakeWorkFaster)"

printf 'G7M4.sh: PASS (all checks)\n' | tee -a "$R"