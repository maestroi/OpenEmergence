#!/bin/sh
# checks/G7town.sh — goal-7 M6 yardstick: real villages get there (GOAL
# outcomes 1, 2 and 6). Builds the binary, plays each village once, all side
# by side, for 28800 ticks with --metrics: seeds 512 612 621 650 (outcome 1:
# each ends a stone village or a town) and seeds 1-5 (outcome 2: at least 3 of
# 5 are a town within 200 days; outcome 1's stone window on seeds 1-3). No
# village is a town before a stone village, and nobody starves by day 120
# (outcome 6). It prints one line for each village: the day it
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
printf '{"rules": [{"name": "disasters", "value": 0}, {"name": "day_talk", "value": 0}]}\n' > "$W/g7town-rules.json" # no fires and no day talk: this is about growing

# play SEED — one run with its metrics file.
play() {
	"$BIN" run --seed "$1" --ticks 28800 --llm stub --metrics "$W/g7town-$1.json" --rules "$W/g7town-rules.json" \
		> "$W/g7town-$1.out" 2>&1 || die "the run of seed $1 failed"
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
		M="$W/g7town-$S.json"; need "$M"
		sd=$(stage_day "$M" 'stone village'); td=$(stage_day "$M" 'town')
		if [ "$td" -ge 0 ] && { [ "$sd" -lt 0 ] || [ "$td" -le "$sd" ]; }; then
			die "seed $S is a town (day $td) without a stone village first (day $sd) — GOAL outcome 2"
		fi
	done
}

# starve6 SEEDS... — outcome 6: nobody dies of hunger by day 120.
starve6() {
	for S in "$@"; do
		M="$W/g7town-$S.json"; need "$M"
		[ "$(starved_120 "$M")" -eq 0 ] || die "somebody starves on seed $S by day 120 — GOAL outcome 6"
	done
	ok "outcome 6: nobody starves by day 120 on seeds $*"
}

# ends1 SEEDS... — outcome 1: each ends a stone village or a town.
ends1() {
	for S in "$@"; do
		M="$W/g7town-$S.json"; need "$M"
		st=$(final_stage "$M")
		case "$st" in
			"stone village"|"town") ok "seed $S ends a $st (GOAL outcome 1)" ;;
			*) die "seed $S ends $st, want stone village or town (GOAL outcome 1)" ;;
		esac
		vill "$S" "$M"
	done
}

if [ $# -ge 2 ]; then
	# CI shape: play only the given seeds (outcome 1 on them; the ordering
	# and starvation legs ride along per seed).
	for S in "$@"; do play "$S" & done
	wait
	ends1 "$@"; order2 "$@"; starve6 "$@"
	exit 0
fi

# full shape: the GOAL's seed sets, all side by side.
for S in 512 612 621 650 1 2 3 4 5; do play "$S" & done
wait

ends1 512 612 621 650

# outcome 2: at least 3 of seeds 1-5 are a town within 200 days.
towns=0
for S in 1 2 3 4 5; do
	M="$W/g7town-$S.json"; need "$M"
	vill "$S" "$M"
	[ "$(final_stage "$M")" = "town" ] && towns=$((towns+1))
done
[ "$towns" -ge 3 ] || die "only $towns of seeds 1-5 are a town within 200 days, want 3 (GOAL outcome 2)"
order2 512 612 621 650 1 2 3 4 5
ok "outcome 2: $towns of seeds 1-5 are a town within 200 days, none a town before its stone village"

# outcome 1's stone window: seeds 1-3 get stone into the store days 100-150.
for S in 1 2 3; do
	[ "$(stone_win "$W/g7town-$S.json")" -gt 0 ] || die "seed $S got no stone into the store between day 100 and 150 (GOAL outcome 1)"
done
ok "outcome 1: seeds 1-3 get stone into the store between day 100 and 150"

starve6 512 612 621 650 1 2 3 4 5
