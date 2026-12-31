#!/bin/sh
# checks/own-plans-save-replay.sh — GOAL outcome 9 (part 1): with
# own_plans on, a save taken in the middle of plans loads and
# continues exactly, and replays exactly. The sim test checks the
# load-continue hash and the replay; the live run saves and replays
# through the binary.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/own-plans-save-replay.txt"; : > "$R"
go test ./internal/sim -run '^TestOwnPlansSaveLoadReplay$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestOwnPlansSaveLoadReplay' || exit 1
go build -o /tmp/opencode/oe-own-plans-save ./cmd/openemergence || exit 1
/tmp/opencode/oe-own-plans-save run --seed 1 --ticks 2000 --llm stub --save /tmp/opencode/own-plans-save.json 2>/dev/null | grep '^state:' | tee -a "$R" || exit 1
/tmp/opencode/oe-own-plans-save replay /tmp/opencode/own-plans-save.json 2>/dev/null | tee -a "$R" | grep -q '^replay ok$' || { printf 'FAIL: replay of the own_plans save did not report replay ok\n' | tee -a "$R"; exit 1; }
echo "own-plans-save-replay: PASS"
