#!/bin/sh
# checks/G7M3.sh — goal-7 M3 yardstick: town can be reached (ACCEPTANCE M3).
# On >=8 of seeds 1-10 the village is a town by day 150, on a map of 64 and on
# a map of 128; and no village is a town before it was a stone village (the
# metrics day rows carry the stage, so the stone-village day must precede the
# first town day). The 20 runs (10 seeds x 2 map sizes) run as parallel
# background jobs with `wait` and the wall time is recorded. Red until M3
# closes. Headless, stub only; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G7M3.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G7M3.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g7m3
W=/tmp/opencode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

SEEDS="1 2 3 4 5 6 7 8 9 10"
T0=$(date +%s)
for size in 64 128; do
	for s in $SEEDS; do
		( "$BIN" run --seed "$s" --ticks 21600 --map-size "$size" --metrics "$W/oe-g7m3-m-$size-$s.json" \
			> "$W/oe-g7m3-out-$size-$s.txt" 2>&1; echo $? > "$W/oe-g7m3-rc-$size-$s" ) &
	done
done
wait
T1=$(date +%s)
echo "wall: $((T1 - T0))s for 10 seeds x 2 map sizes x 21600 ticks in parallel" >> "$R"

for size in 64 128; do
	towns=0
	for s in $SEEDS; do
		[ "$(cat "$W/oe-g7m3-rc-$size-$s")" = "0" ] \
			|| { tail -3 "$W/oe-g7m3-out-$size-$s.txt" | tee -a "$R"; die "seed $s map $size: run failed (rc $(cat "$W/oe-g7m3-rc-$size-$s"))"; }
		m="$W/oe-g7m3-m-$size-$s.json"
		last=$(jq -r '.days | last | .stage // "none"' "$m" 2>/dev/null) || die "seed $s map $size: metrics carry no per-day stage"
		[ "$last" = "none" ] && die "seed $s map $size: the day rows carry no stage (ACCEPTANCE M3)"
		if [ "$last" = "town" ]; then
			towns=$((towns + 1))
			# No village is a town before it was a stone village.
			ft=$(jq -r '[.days[] | select(.stage == "town") | .day] | min // -1' "$m")
			fs=$(jq -r '[.days[] | select(.stage == "stone village") | .day] | min // -1' "$m")
			{ [ "$fs" -ge 0 ] && [ "$fs" -lt "$ft" ]; } \
				|| die "seed $s map $size: a town with no stone village before it (first stone day $fs, first town day $ft)"
		fi
	done
	[ "$towns" -ge 8 ] || die "map $size: $towns of 10 seeds are a town by day 150, want >=8 (ACCEPTANCE M3)"
	ok "map $size: $towns of seeds 1-10 are a town by day 150, none a town before a stone village"
done

printf 'G7M3.sh: PASS (all checks)\n' | tee -a "$R"