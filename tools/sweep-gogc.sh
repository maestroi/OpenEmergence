#!/bin/sh
# tools/sweep-gogc.sh — the G6M1 leg-3 shape (200 runs, 144 ticks, 10
# settings x seeds 1-20) measured serial (--jobs 1) vs parallel (--jobs 4)
# for each GOGC value; prints best wall per leg and the ratio. The sweep's
# job pool runs worlds concurrently, so the collective heap churns GC at
# GOGC=100; this finds the GC target that gives the pool its >=3x wall
# speedup (GOAL outcome 1) without lowering the floor. Usage:
#   sh tools/sweep-gogc.sh [BIN] [REPS]   (BIN defaults to /tmp/opencode/oe-g6m1)
set -u
BIN=${1:-/tmp/opencode/oe-g6m1}
REPS=${2:-2}
W=$(mktemp -d /tmp/opencode/gogc-sweep.XXXXXX) || exit 1
trap 'rm -rf "$W"' EXIT
printf '[{"name":"a","rules":{"eat_relief":20}},{"name":"b","rules":{"eat_relief":60}},{"name":"c","rules":{"chop_wood":1}},{"name":"d","rules":{"chop_wood":4}},{"name":"e","rules":{"house_beds":2}},{"name":"f","rules":{"house_beds":8}},{"name":"g","rules":{"carry_cap":5}},{"name":"h","rules":{"carry_cap":25}},{"name":"i","rules":{"storehouse_cap":50}},{"name":"j","rules":{"storehouse_cap":500}}]\n' > "$W/ten.json"
for g in 100 200 300 400 800; do
	best1=99999999
	best4=99999999
	i=0
	while [ "$i" -lt "$REPS" ]; do
		s=$(date +%s%N)
		GOGC=$g "$BIN" sweep --vary "$W/ten.json" --seeds 1-20 --ticks 144 --llm stub --jobs 1 >/dev/null 2>&1
		e=$(date +%s%N)
		ms=$(( (e - s) / 1000000 ))
		[ "$ms" -lt "$best1" ] && best1=$ms
		s=$(date +%s%N)
		GOGC=$g "$BIN" sweep --vary "$W/ten.json" --seeds 1-20 --ticks 144 --llm stub --jobs 4 >/dev/null 2>&1
		e=$(date +%s%N)
		ms=$(( (e - s) / 1000000 ))
		[ "$ms" -lt "$best4" ] && best4=$ms
		i=$(( i + 1 ))
	done
	awk -v g="$g" -v s="$best1" -v p="$best4" 'BEGIN{printf "GOGC=%s serial=%dms parallel=%dms ratio=%.2fx\n", g, s, p, s/p}'
done