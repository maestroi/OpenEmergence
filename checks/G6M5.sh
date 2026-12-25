#!/bin/sh
# checks/G6M5.sh — goal-6 merged M3+M4+M5 yardstick (ACCEPTANCE M3/M4/M5,
# GOAL outcomes 2/3/4): ONE `sweep --seeds 1-10 --ticks 4320` run with the
# default rules asserts all three column sets from its table — the
# starved-with-food-in-store column 0 (M3), >=8 of seeds 1-10 with nobody
# starving (M4) and >=8 of seeds 1-10 with >=3 houses, >=1 birth and >=25
# villagers alive on day 30 (from 20) (M5). T5 2026-12-24: "one run of that
# table proves all three". G6M3.sh/G6M4.sh carry the same assertions as
# regression gates. Headless, stub only; artifacts under /tmp/opencode;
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

# M3 (GOAL outcome 2): the starved-with-food-in-store column is 0 …
[ "$(wc -l < "$W/oe-g6m5.csv")" = "2" ] || die "--out holds $(wc -l < "$W/oe-g6m5.csv") lines, want header + 1 row"
sf=$(awk -F, 'NR==2{print $4}' "$W/oe-g6m5.csv")
[ -n "$sf" ] || die "sweep printed no row for the setting"
[ "$sf" = "0" ] || die "starved-with-food-in-store column is $sf, want 0 (ACCEPTANCE M3)"
# … and so is every per-seed count behind it (the row is the sum).
bad=$(grep -E '^default seed [0-9]+: .*starved_food=[1-9]' "$W/oe-g6m5.err")
[ -z "$bad" ] || die "a seed starved with food in store: $bad"
ok "seeds 1-10, 4320 ticks, default rules: starved-with-food-in-store 0 (column and every seed)"

# M4 (GOAL outcome 3): on at least 8 of seeds 1-10 nobody starves, and the
# goal-4 baseline is beaten, not contradicted (seed 1 ended 17 of 20 alive).
good4=0; bad4=""
for S in 1 2 3 4 5 6 7 8 9 10; do
	line=$(grep "^default seed $S: " "$W/oe-g6m5.err") || die "no per-seed line for seed $S"
	st=$(printf '%s' "$line" | sed 's/.*starved=\([0-9]*\) .*/\1/')
	if [ "$st" = "0" ]; then good4=$((good4 + 1)); else bad4="$bad4 $S($st)"; fi
done
[ "$good4" -ge 8 ] || die "only $good4 of seeds 1-10 end with nobody starved (starved:$bad4), want >= 8 (ACCEPTANCE M4)"
a1=$(grep "^default seed 1: " "$W/oe-g6m5.err" | sed 's/.*alive=\([0-9]*\) .*/\1/')
[ "$a1" -ge 17 ] || die "seed 1 ends $a1 alive, below the goal-4 baseline 17 — the baseline is contradicted (GOAL Known from goal 4)"
ok "seeds 1-10, 4320 ticks: $good4 of 10 end with nobody starved; seed 1 alive $a1 >= 17 (goal-4 baseline beaten)"

# M5 (GOAL outcome 4): the village grows.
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

printf 'G6M5.sh: PASS (all three column sets: M3 starved-with-food 0, M4 nobody-starved >=8/10, M5 growth >=8/10)\n' | tee -a "$R"
