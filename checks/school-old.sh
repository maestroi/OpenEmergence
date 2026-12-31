#!/bin/sh
# checks/school-old.sh — GOAL outcome 7: with `school` 0 the run ends in
# the state of the version before this goal (seeds 1-3, 14400 ticks), and a
# save from before the rule loads with `school` 0. The sim test pins the
# hashes version 0.15.5 gives; the live run repeats seed 1.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/school-old.txt"; : > "$R"
go test ./internal/sim -run '^TestSchoolOffIsTheOldGame$|^TestSchoolOldSaveLoadsOff$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestSchoolOffIsTheOldGame' || exit 1
go build -o /tmp/opencode/oe-school-old ./cmd/openemergence || exit 1
printf '{"rules":[{"name":"school","value":0},{"name":"spread_day","value":0},{"name":"day_talk","value":0},{"name":"own_plans","value":0}]}\n' > /tmp/opencode/school-off.json
state=$(/tmp/opencode/oe-school-old run --seed 1 --ticks 14400 --llm stub --rules /tmp/opencode/school-off.json 2>/dev/null | grep '^state:') || exit 1
printf '%s\n' "$state" | tee -a "$R"
[ "$state" = "state: 15f923006e48f5fb" ] || { printf 'FAIL: seed 1 with school 0 ends %s, want state: 15f923006e48f5fb\n' "$state" | tee -a "$R"; exit 1; }
echo "school-old: PASS"
