#!/bin/sh
# checks/G6M4.sh — goal-6 M4 yardstick: the village lasts (ACCEPTANCE M4 +
# GOAL outcome 3). On at least 8 of seeds 1-10 nobody starves in 30 game days
# with the default rules, and the goal-4 baseline is beaten, not contradicted
# (GOAL "Known from goal 4": seed 1 ended 17 of 20 alive). Red until M4
# closes. Headless, stub only; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G6M4.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G6M4.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g6m4
W=/tmp/opencode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

printf '[{"name":"default"}]\n' > "$W/oe-g6m4-vary.json"
"$BIN" sweep --vary "$W/oe-g6m4-vary.json" --seeds 1-10 --ticks 4320 --llm stub \
	--out "$W/oe-g6m4.csv" > "$W/oe-g6m4.out" 2> "$W/oe-g6m4.err" \
	|| die "sweep failed (rc $?)"

good=0; badseeds=""
for S in 1 2 3 4 5 6 7 8 9 10; do
	line=$(grep "^default seed $S: " "$W/oe-g6m4.err") || die "no per-seed line for seed $S"
	st=$(printf '%s' "$line" | sed 's/.*starved=\([0-9]*\) .*/\1/')
	if [ "$st" = "0" ]; then good=$((good + 1)); else badseeds="$badseeds $S($st)"; fi
done
[ "$good" -ge 8 ] || die "only $good of seeds 1-10 end with nobody starved (starved:$badseeds), want >= 8 (ACCEPTANCE M4)"
a1=$(grep "^default seed 1: " "$W/oe-g6m4.err" | sed 's/.*alive=\([0-9]*\) .*/\1/')
[ "$a1" -ge 17 ] || die "seed 1 ends $a1 alive, below the goal-4 baseline 17 — the baseline is contradicted (GOAL Known from goal 4)"
ok "seeds 1-10, 4320 ticks: $good of 10 end with nobody starved; seed 1 alive $a1 >= 17 (goal-4 baseline beaten)"

printf 'G6M4.sh: PASS (all checks)\n' | tee -a "$R"
