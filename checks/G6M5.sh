#!/bin/sh
# checks/G6M5.sh — goal-6 M5 yardstick: the village grows (ACCEPTANCE M5 +
# GOAL outcome 4). On at least 8 of seeds 1-10 the default run ends with
# >=3 houses, >=1 birth and >=25 villagers alive on day 30 (from 20).
# Red until M5 closes. Headless, stub only; artifacts under /tmp/opencode;
# report to $(git rev-parse --git-dir)/openloop-evidence/G6M5.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G6M5.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g6m5
W=/tmp/opencode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

printf '[{"name":"default"}]\n' > "$W/oe-g6m5-vary.json"
"$BIN" sweep --vary "$W/oe-g6m5-vary.json" --seeds 1-10 --ticks 4320 --llm stub \
	--out "$W/oe-g6m5.csv" > "$W/oe-g6m5.out" 2> "$W/oe-g6m5.err" \
	|| die "sweep failed (rc $?)"

good=0; badseeds=""
for S in 1 2 3 4 5 6 7 8 9 10; do
	line=$(grep "^default seed $S: " "$W/oe-g6m5.err") || die "no per-seed line for seed $S"
	h=$(printf '%s' "$line" | sed 's/.*houses=\([0-9]*\) births=.*/\1/')
	b=$(printf '%s' "$line" | sed 's/.*births=\([0-9]*\) births_by_day=.*/\1/')
	a=$(printf '%s' "$line" | sed 's/.*alive=\([0-9]*\) .*/\1/')
	if [ "$h" -ge 3 ] && [ "$b" -ge 1 ] && [ "$a" -ge 25 ]; then
		good=$((good + 1))
	else
		badseeds="$badseeds $S(alive=$a,houses=$h,births=$b)"
	fi
done
[ "$good" -ge 8 ] || die "only $good of seeds 1-10 grow (houses>=3, births>=1, alive>=25) — failing:$badseeds (ACCEPTANCE M5)"
# The row's births/houses columns are the sum of the per-seed numbers.
rb=$(awk -F, 'NR==2{print $6}' "$W/oe-g6m5.csv")
sum=0
for S in 1 2 3 4 5 6 7 8 9 10; do
	sum=$((sum + $(grep "^default seed $S: " "$W/oe-g6m5.err" | sed 's/.*births=\([0-9]*\) births_by_day=.*/\1/')))
done
[ "$rb" = "$sum" ] || die "the row's births column $rb is not the per-seed sum $sum"
ok "seeds 1-10, 4320 ticks: $good of 10 grow (>=3 houses, >=1 birth, >=25 alive); row births $rb = sum $sum"

printf 'G6M5.sh: PASS (all checks)\n' | tee -a "$R"
