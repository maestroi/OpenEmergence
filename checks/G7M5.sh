#!/bin/sh
# checks/G7M5.sh — goal-7 M5 yardstick: tools pay off (ACCEPTANCE M5).
# On >=8 of seeds 1-10, from day 150 to day 200 (the 50 completed window days
# 150..199; day 200 begins at tick 28800), the village brings in more goods
# per working villager than the same village with tool effects off (`town` 0
# vs 1). The metrics day rows carry the goods that arrived (goods_arrived) and
# the working villagers (workers); the paired runs (10 seeds x town 0/1) run
# as parallel background jobs with `wait` and the wall time is recorded. Red
# until M5 closes. Headless, stub only; artifacts under /tmp/opencode; report
# to $(git rev-parse --git-dir)/openloop-evidence/G7M5.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G7M5.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g7m5
W=/tmp/opencode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

printf '{"rules":[{"name":"town","value":0}]}\n' > "$W/oe-g7m5-town0.json"
SEEDS="1 2 3 4 5 6 7 8 9 10"
T0=$(date +%s)
for s in $SEEDS; do
	( "$BIN" run --seed "$s" --ticks 28800 --metrics "$W/oe-g7m5-m1-$s.json" \
		> "$W/oe-g7m5-out1-$s.txt" 2>&1; echo $? > "$W/oe-g7m5-rc1-$s" ) &
	( "$BIN" run --seed "$s" --ticks 28800 --rules "$W/oe-g7m5-town0.json" --metrics "$W/oe-g7m5-m0-$s.json" \
		> "$W/oe-g7m5-out0-$s.txt" 2>&1; echo $? > "$W/oe-g7m5-rc0-$s" ) &
done
wait
T1=$(date +%s)
echo "wall: $((T1 - T0))s for 10 paired seeds x 28800 ticks in parallel" >> "$R"

wins=0
for s in $SEEDS; do
	for pair in 1 0; do
		[ "$(cat "$W/oe-g7m5-rc$pair-$s")" = "0" ] \
			|| { tail -3 "$W/oe-g7m5-out$pair-$s.txt" | tee -a "$R"; die "seed $s town $pair: run failed (rc $(cat "$W/oe-g7m5-rc$pair-$s"))"; }
	done
	# goods per working villager over the window days 150..199
	r1=$(jq -r '[.days[] | select(.day >= 150 and .day <= 199)] | (map(.goods_arrived // 0) | add) as $g | (map(.workers // 0) | add) as $w | if $w > 0 then ($g / $w) else "noworkers" end' "$W/oe-g7m5-m1-$s.json")
	r0=$(jq -r '[.days[] | select(.day >= 150 and .day <= 199)] | (map(.goods_arrived // 0) | add) as $g | (map(.workers // 0) | add) as $w | if $w > 0 then ($g / $w) else "noworkers" end' "$W/oe-g7m5-m0-$s.json")
	[ "$r1" != "noworkers" ] && [ "$r0" != "noworkers" ] \
		|| die "seed $s: the window days carry no working villagers (goods_arrived/workers missing?)"
	[ "$r1" = "$r0" ] && die "seed $s: tools changed nothing ($r1 == $r0) — the town rule must switch the tool effects"
	awk -v a="$r1" -v b="$r0" 'BEGIN { exit !(a > b) }' \
		|| die "seed $s: town 1 brings no more goods per working villager than town 0 ($r1 vs $r0)"
	wins=$((wins + 1))
done
[ "$wins" -ge 8 ] || die "tools pay off on $wins of 10 seeds, want >=8 (ACCEPTANCE M5)"
ok "on $wins of seeds 1-10 the village brings in more goods per working villager (days 150-200) with tools than with town 0"

printf 'G7M5.sh: PASS (all checks)\n' | tee -a "$R"