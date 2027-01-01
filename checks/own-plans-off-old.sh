#!/bin/sh
# checks/own-plans-off-old.sh — GOAL outcome 8: with own_plans 0,
# seeds 1 to 3 for 14400 ticks end in the same state as version
# 0.17.0. The sim test pins the three hashes; the live run repeats
# them through the binary.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/own-plans-off-old.txt"; : > "$R"
go test ./internal/sim -run '^TestOwnPlansOffIsTheOldGame$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestOwnPlansOffIsTheOldGame' || exit 1
go test ./internal/sim -run '^TestOwnPlansOldSaveLoadsOff$' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestOwnPlansOldSaveLoadsOff' || exit 1
go build -o /tmp/opencode/oe-own-plans-off ./cmd/openemergence || exit 1
printf '{"rules":[{"name":"own_plans","value":0}]}\n' > /tmp/opencode/own-plans-off.json
for pair in "1 2cc143a27605c263" "2 6880b197fe48ada2" "3 6cd9a2e9551facad"; do
	set -- $pair
	state=$(/tmp/opencode/oe-own-plans-off run --seed "$1" --ticks 14400 --llm stub --rules /tmp/opencode/own-plans-off.json 2>/dev/null | grep '^state:') || exit 1
	printf '%s\n' "$state" | tee -a "$R"
	[ "$state" = "state: $2" ] || { printf 'FAIL: seed %s with own_plans 0 ends %s, want state: %s\n' "$1" "$state" "$2" | tee -a "$R"; exit 1; }
done
echo "own-plans-off-old: PASS"
