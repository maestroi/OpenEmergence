#!/bin/sh
# checks/G6M6.sh — goal-6 M6 yardstick: not tuned to those maps (ACCEPTANCE
# M6 + GOAL outcome 5). With the same default rules, at least 7 of seeds 11-20
# meet the M4 and M5 outcomes (nobody starves, >=3 houses, >=1 birth, >=25
# alive on day 30). Red until M6 closes. Headless, stub only; artifacts under
# /tmp/opencode; report to $(git rev-parse --git-dir)/openloop-evidence/G6M6.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G6M6.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g6m6
W=/tmp/opencode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

printf '[{"name":"default"}]\n' > "$W/oe-g6m6-vary.json"
"$BIN" sweep --vary "$W/oe-g6m6-vary.json" --seeds 11-20 --ticks 4320 --llm stub \
	--out "$W/oe-g6m6.csv" > "$W/oe-g6m6.out" 2> "$W/oe-g6m6.err" \
	|| die "sweep failed (rc $?)"

good=0; badseeds=""
for S in 11 12 13 14 15 16 17 18 19 20; do
	line=$(grep "^default seed $S: " "$W/oe-g6m6.err") || die "no per-seed line for seed $S"
	h=$(printf '%s' "$line" | sed 's/.*houses=\([0-9]*\) births=.*/\1/')
	b=$(printf '%s' "$line" | sed 's/.*births=\([0-9]*\) births_by_day=.*/\1/')
	a=$(printf '%s' "$line" | sed 's/.*alive=\([0-9]*\) .*/\1/')
	st=$(printf '%s' "$line" | sed 's/.*starved=\([0-9]*\) .*/\1/')
	if [ "$st" = "0" ] && [ "$h" -ge 3 ] && [ "$b" -ge 1 ] && [ "$a" -ge 25 ]; then
		good=$((good + 1))
	else
		badseeds="$badseeds $S(alive=$a,starved=$st,houses=$h,births=$b)"
	fi
done
[ "$good" -ge 7 ] || die "only $good of seeds 11-20 meet the M4+M5 outcomes (ACCEPTANCE M6) — failing:$badseeds"
ok "seeds 11-20, 4320 ticks: $good of 10 meet the M4+M5 outcomes with the same defaults"

printf 'G6M6.sh: PASS (all checks)\n' | tee -a "$R"
