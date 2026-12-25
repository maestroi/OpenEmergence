#!/bin/sh
# checks/G7M7.sh — goal-7 M7 yardstick: nobody pays for it (ACCEPTANCE M7).
# On seeds 1-10 there are no more deaths (the town-rule-on world) and on
# average no fewer people on day 30 and day 120 than with the rule `town` on 0
# (the paired `town` 0/1 runs at 17280 ticks = day 120; the metrics day rows
# carry the population and the deaths). The 20 runs run as parallel background
# jobs with `wait` and the wall time is recorded. Red until M7 closes. Headless,
# stub only; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G7M7.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G7M7.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g7m7
W=/tmp/opencode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

printf '{"rules":[{"name":"town","value":0}]}\n' > "$W/oe-g7m7-town0.json"
SEEDS="1 2 3 4 5 6 7 8 9 10"
T0=$(date +%s)
for s in $SEEDS; do
	( "$BIN" run --seed "$s" --ticks 17280 --metrics "$W/oe-g7m7-m1-$s.json" \
		> "$W/oe-g7m7-out1-$s.txt" 2>&1; echo $? > "$W/oe-g7m7-rc1-$s" ) &
	( "$BIN" run --seed "$s" --ticks 17280 --rules "$W/oe-g7m7-town0.json" --metrics "$W/oe-g7m7-m0-$s.json" \
		> "$W/oe-g7m7-out0-$s.txt" 2>&1; echo $? > "$W/oe-g7m7-rc0-$s" ) &
done
wait
T1=$(date +%s)
echo "wall: $((T1 - T0))s for 10 paired seeds x 17280 ticks in parallel" >> "$R"

d30=0; d120=0
for s in $SEEDS; do
	for pair in 1 0; do
		[ "$(cat "$W/oe-g7m7-rc$pair-$s")" = "0" ] \
			|| { tail -3 "$W/oe-g7m7-out$pair-$s.txt" | tee -a "$R"; die "seed $s town $pair: run failed (rc $(cat "$W/oe-g7m7-rc$pair-$s"))"; }
	done
	# No more deaths with the rule on: the town-1 world records none.
	jq -e '([.days[].deaths[]?] | length) == 0' "$W/oe-g7m7-m1-$s.json" >/dev/null 2>&1 \
		|| die "seed $s: the town-on world recorded a death (ACCEPTANCE M7: nobody pays for it)"
	p1_30=$(jq -r '.days[] | select(.day == 30) | .population' "$W/oe-g7m7-m1-$s.json")
	p0_30=$(jq -r '.days[] | select(.day == 30) | .population' "$W/oe-g7m7-m0-$s.json")
	p1_120=$(jq -r '.days[] | select(.day == 120) | .population' "$W/oe-g7m7-m1-$s.json")
	p0_120=$(jq -r '.days[] | select(.day == 120) | .population' "$W/oe-g7m7-m0-$s.json")
	[ -n "$p1_30" ] && [ -n "$p0_30" ] && [ -n "$p1_120" ] && [ -n "$p0_120" ] \
		|| die "seed $s: the day 30/120 rows carry no population"
	d30=$((d30 + p1_30 - p0_30))
	d120=$((d120 + p1_120 - p0_120))
done
[ "$d30" -ge 0 ] || die "day 30 population is $d30 below the town-0 world on average (ACCEPTANCE M7)"
[ "$d120" -ge 0 ] || die "day 120 population is $d120 below the town-0 world on average (ACCEPTANCE M7)"
ok "seeds 1-10 @17280: no deaths with the rule on; day 30 and day 120 populations no fewer than town 0 (sums +$d30 / +$d120)"

printf 'G7M7.sh: PASS (all checks)\n' | tee -a "$R"