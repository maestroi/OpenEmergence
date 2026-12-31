#!/bin/sh
# checks/G7town.sh — goal-7 M6 yardstick: real villages get there (GOAL
# outcomes 1, 2 and 6). Builds the binary, plays each village once, all side
# by side, with --metrics: seeds 512 612 621 650 for 17280 ticks (outcome 1:
# each ends a stone village or a town), seeds 1-5 for 28800 (outcome 2: at
# least 3 of 5 are a town within 200 days, no village a town before a stone
# village; outcome 1's stone window on seeds 1-3) and seeds 1-5 with `town` 0
# for 17280 (outcome 6). It prints one line for each village: the day it
# became a stone village and a town, the people at the end, the stone between
# day 100 and 150, tools made. With two seeds as arguments it plays only those
# (for CI: GOAL "Done means" — outcome 1 on seeds 512 and 650). Red until M6
# closes. Headless, stub only; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G7town.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G7town.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
command -v jq >/dev/null 2>&1 || die "jq missing"
BIN=/tmp/opencode/oe-g7town
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
W=/tmp/opencode
# The outcome is goal-7's, so the world is goal-7's: pin every later
# default that moves a village (care, go_home, life_days, child_days,
# real_names from the main merge; disasters and school from goals 9 and
# 10, and the spread-out day), as checks/G7page.sh does. With only nature 0 the seeds are one
# person or one stone bank short of the stage on the current defaults.
PIN='{"name": "care", "value": 0}, {"name": "go_home", "value": 0}, {"name": "life_days", "value": 120}, {"name": "child_days", "value": 12}, {"name": "real_names", "value": 0}, {"name": "disasters", "value": 0}, {"name": "school", "value": 0}, {"name": "spread_day", "value": 0}, {"name": "day_talk", "value": 0}'
printf '{"rules": [{"name": "town", "value": 0}, {"name": "nature", "value": 0}, %s]}\n' "$PIN" > "$W/g7town-town0.json"
printf '{"rules": [{"name": "nature", "value": 0}, %s]}\n' "$PIN" > "$W/g7town-nature0.json"

# play TAG SEED TICKS [RULESFILE] — one run with its metrics file.
play() {
	if [ $# -ge 4 ]; then
		"$BIN" run --seed "$2" --ticks "$3" --llm stub --metrics "$W/g7town-$1.json" --rules "$4" \
			> "$W/g7town-$1.out" 2>&1 || die "run $1 (seed $2) failed"
	else
		"$BIN" run --seed "$2" --ticks "$3" --llm stub --metrics "$W/g7town-$1.json" \
			> "$W/g7town-$1.out" 2>&1 || die "run $1 (seed $2) failed"
	fi
}
need() { [ -s "$1" ] || die "missing metrics file $1"; }

# the metrics readers (jq over one run's metrics file)
final_stage() { jq -r '.days[-1].stage' "$1"; }
stage_day()   { jq -r --arg s "$2" '[.days[] | select(.stage==$s) | .day][0] // -1' "$1"; }
people()      { jq -r '.days[-1].population' "$1"; }
stone_win()   { jq -r '[.days[] | select(.day>=100 and .day<=150) | .stone_in] | add // 0' "$1"; }
tools_made()  { jq -r '[.days[].tools] as $t | [range(0; ($t|length)-1) | select($t[.+1] > $t[.]) | $t[.+1] - $t[.]] | add // 0' "$1"; }
starved_120() { jq -r '[.days[] | select(.day<=120) | .deaths[] | select(.cause=="starved")] | length' "$1"; }

# one line per village: the day it became a stone village and a town, the
# people at the end, the stone between day 100 and 150, tools made.
vill() {
	printf 'seed %s: stone village day %s, town day %s, people %s, stone d100-150 %s, tools made %s\n' \
		"$1" "$(stage_day "$2" 'stone village')" "$(stage_day "$2" 'town')" \
		"$(people "$2")" "$(stone_win "$2")" "$(tools_made "$2")" | tee -a "$R"
}

# order2 SEEDS... — outcome 2's ordering leg: no village is a town before it
# was a stone village.
order2() {
	for S in "$@"; do
		M="$W/g7town-b$S.json"; need "$M"
		sd=$(stage_day "$M" 'stone village'); td=$(stage_day "$M" 'town')
		if [ "$td" -ge 0 ] && { [ "$sd" -lt 0 ] || [ "$td" -le "$sd" ]; }; then
			die "seed $S is a town (day $td) without a stone village first (day $sd) — GOAL outcome 2"
		fi
	done
}

# starve6 SEEDS... — outcome 6: nobody dies of hunger by day 120 with town 1
# in a village where nobody does with town 0.
starve6() {
	for S in "$@"; do
		A="$W/g7town-c$S.json"; B="$W/g7town-b$S.json"; need "$A"; need "$B"
		if [ "$(starved_120 "$A")" -eq 0 ] && [ "$(starved_120 "$B")" -gt 0 ]; then
			die "seed $S starves with town 1 by day 120 where town 0 does not — GOAL outcome 6"
		fi
	done
}

if [ $# -ge 2 ]; then
	# CI shape: play only the given seeds (outcome 1 on them; the ordering
	# and starvation legs ride along per seed).
	play a$1 "$1" 17280 "$W/g7town-nature0.json" & play b$1 "$1" 28800 "$W/g7town-nature0.json" & play c$1 "$1" 17280 "$W/g7town-town0.json" &
	play a$2 "$2" 17280 "$W/g7town-nature0.json" & play b$2 "$2" 28800 "$W/g7town-nature0.json" & play c$2 "$2" 17280 "$W/g7town-town0.json" &
	wait
	for S in "$1" "$2"; do
		M="$W/g7town-a$S.json"; need "$M"
		st=$(final_stage "$M")
		case "$st" in
			"stone village"|"town") ok "seed $S ends a $st (GOAL outcome 1)" ;;
			*) die "seed $S ends $st, want stone village or town (GOAL outcome 1)" ;;
		esac
		vill "$S" "$M"
	done
	order2 "$1" "$2"; starve6 "$1" "$2"
	exit 0
fi

# full shape: the GOAL's seed sets, all side by side.
for S in 512 612 621 650; do play a$S "$S" 17280 "$W/g7town-nature0.json" & done
for S in 1 2 3 4 5; do
	play b$S "$S" 28800 "$W/g7town-nature0.json" &
	play c$S "$S" 17280 "$W/g7town-town0.json" &
done
wait

# outcome 1: the four stone-poor seeds end a stone village or a town.
for S in 512 612 621 650; do
	M="$W/g7town-a$S.json"; need "$M"
	st=$(final_stage "$M")
	case "$st" in
		"stone village"|"town") ok "seed $S ends a $st" ;;
		*) die "seed $S ends $st, want stone village or town (GOAL outcome 1)" ;;
	esac
	vill "$S" "$M"
done

# outcome 2: at least 3 of seeds 1-5 are a town within 200 days.
towns=0
for S in 1 2 3 4 5; do
	M="$W/g7town-b$S.json"; need "$M"
	vill "$S" "$M"
	[ "$(final_stage "$M")" = "town" ] && towns=$((towns+1))
done
[ "$towns" -ge 3 ] || die "only $towns of seeds 1-5 are a town within 200 days, want 3 (GOAL outcome 2)"
order2 1 2 3 4 5
ok "outcome 2: $towns of seeds 1-5 are a town within 200 days, none a town before its stone village"

# outcome 1's stone window: seeds 1-3 get stone into the store days 100-150.
for S in 1 2 3; do
	[ "$(stone_win "$W/g7town-b$S.json")" -gt 0 ] || die "seed $S got no stone into the store between day 100 and 150 (GOAL outcome 1)"
done
ok "outcome 1: seeds 1-3 get stone into the store between day 100 and 150"

starve6 1 2 3 4 5
ok "outcome 6: no seed starves with town 1 by day 120 where town 0 does not"
