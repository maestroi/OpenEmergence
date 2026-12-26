#!/bin/sh
# checks/G8nature.sh — goal-8 M6 yardstick: real villages live with it (GOAL
# outcomes 1, 2, 3 and 5). Builds the binary, plays seeds 1-5, 512 and 650
# for 28800 ticks with `nature` 1 and with 0, all side by side, each once,
# and reads the outcomes from the metrics files, one line for each village:
# the trees standing on day 200 against the map's, the saplings planted, the
# winter root harvests, the henhouses with their hens and gathered eggs, and
# the starved deaths beside the nature-0 run. With seeds as arguments it
# plays only those and checks outcomes 1 and 5 (for CI: GOAL "Done means" —
# outcomes 1 and 5 on seeds 1 and 512). Red until M6 closes. Headless, stub
# only; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G8nature.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G8nature.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
command -v jq >/dev/null 2>&1 || die "jq missing"
BIN=/tmp/opencode/oe-g8nature
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
W=/tmp/opencode
printf '{"rules": [{"name": "nature", "value": 0}]}\n' > "$W/g8nature-nature0.json"

# play1 TAG SEED NATURE — one run; NATURE 0 goes through the rules file.
play1() {
	if [ "$3" = "0" ]; then
		"$BIN" run --seed "$2" --ticks 28800 --llm stub --rules "$W/g8nature-nature0.json" \
			--metrics "$W/g8nature-$1.json" > "$W/g8nature-$1.out" 2>&1 \
			|| die "run $1 (seed $2, nature $3) failed"
	else
		"$BIN" run --seed "$2" --ticks 28800 --llm stub \
			--metrics "$W/g8nature-$1.json" > "$W/g8nature-$1.out" 2>&1 \
			|| die "run $1 (seed $2, nature $3) failed"
	fi
}
need() { [ -s "$1" ] || die "missing metrics file $1"; }

# the metrics readers (jq over one run's metrics file)
tree_pct() { jq -r '.days[-1].trees*100 / .terrain.tree | floor' "$1"; }
saplings() { jq -r '[.days[].saplings] | add // 0' "$1"; }
winters()  { jq -r '[.days[] | select(.season=="winter" and .year>=2)] | group_by(.year) | length' "$1"; }
roots_ok() { jq -r '[.days[] | select(.season=="winter" and .year>=2)] | group_by(.year) | map((map(.roots)|add) > 0) | all' "$1"; }
hens_eggs() { jq -r '"\(.days[-1].henhouses) \(.days[-1].hens) \([.days[].eggs] | add // 0)"' "$1"; }
starved()  { jq -r '[.days[].deaths[] | select(.cause=="starved")] | length' "$1"; }

# vill SEED — the one line for each village: the day-200 forest, the nature
# work, the chickens and the starvation beside the nature-0 run.
vill() {
	A="$W/g8nature-a$1.json"; B="$W/g8nature-b$1.json"; need "$A"; need "$B"
	SEED="$1"
	set -- $(hens_eggs "$A")
	printf 'seed %s: trees %s%% of the map, saplings %s, winter roots %s, henhouses %s hens %s eggs %s, starved %s (nature 0 %s)\n' \
		"$SEED" "$(tree_pct "$A")" "$(saplings "$A")" "$(roots_ok "$A")" "$1" "$2" "$3" \
		"$(starved "$A")" "$(starved "$B")" | tee -a "$R"
}

# forest1 SEEDS... — outcome 1: at least 40% of the trees the map began with
# stand on day 200, and saplings were planted on every one of them.
forest1() {
	for S in "$@"; do
		A="$W/g8nature-a$S.json"; need "$A"
		p=$(tree_pct "$A"); sp=$(saplings "$A")
		if [ "$p" -lt 40 ]; then
			die "seed $S has $p% of its trees standing on day 200, want 40 (GOAL outcome 1)"
		fi
		if [ "$sp" -lt 1 ]; then
			die "seed $S planted no sapling (GOAL outcome 1)"
		fi
	done
	ok "outcome 1: every seed keeps 40%+ of its trees and plants saplings"
}

# starve5 SEEDS... — outcome 5: nobody starves by day 200 with nature 1
# than with nature 0.
starve5() {
	for S in "$@"; do
		A="$W/g8nature-a$S.json"; B="$W/g8nature-b$S.json"; need "$A"; need "$B"
		na=$(starved "$A"); n0=$(starved "$B")
		if [ "$na" -gt "$n0" ]; then
			die "seed $S starves $na with nature 1 where nature 0 starves $n0 (GOAL outcome 5)"
		fi
	done
	ok "outcome 5: no seed starves more with nature 1 than with nature 0"
}

if [ $# -ge 1 ]; then
	# CI shape: play only the given seeds, check outcomes 1 and 5.
	for S in "$@"; do
		play1 "a$S" "$S" 1 & play1 "b$S" "$S" 0 &
	done
	wait
	for S in "$@"; do vill "$S"; done
	forest1 "$@"; starve5 "$@"
	exit 0
fi

# full shape: the GOAL's seeds, nature 1 beside nature 0, all side by side.
for S in 1 2 3 4 5 512 650; do
	play1 "a$S" "$S" 1 & play1 "b$S" "$S" 0 &
done
wait
for S in 1 2 3 4 5 512 650; do vill "$S"; done

forest1 1 2 3 4 5 512 650

# outcome 2: on seeds 1-5 roots are harvested in the winter of every year
# after the first.
for S in 1 2 3 4 5; do
	A="$W/g8nature-a$S.json"; need "$A"
	w=$(winters "$A")
	if [ "$w" -lt 4 ]; then
		die "seed $S has $w winters after the first in 200 days, want 4 (GOAL outcome 2)"
	fi
	if [ "$(roots_ok "$A")" != "true" ]; then
		die "seed $S harvests no roots in some winter after the first (GOAL outcome 2)"
	fi
done
ok "outcome 2: seeds 1-5 harvest roots in every winter after the first"

# outcome 3: at least 4 of seeds 1-5 have a henhouse with living hens and
# gathered eggs on day 200.
chix=0
for S in 1 2 3 4 5; do
	A="$W/g8nature-a$S.json"; need "$A"
	set -- $(hens_eggs "$A")
	if [ "$1" -ge 1 ] && [ "$2" -ge 1 ] && [ "$3" -ge 1 ]; then
		chix=$((chix+1))
	fi
done
if [ "$chix" -lt 4 ]; then
	die "only $chix of seeds 1-5 keep a henhouse with hens and gathered eggs on day 200, want 4 (GOAL outcome 3)"
fi
ok "outcome 3: $chix of seeds 1-5 have a henhouse with living hens and gathered eggs"

starve5 1 2 3 4 5 512 650