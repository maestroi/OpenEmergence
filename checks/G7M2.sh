#!/bin/sh
# checks/G7M2.sh — goal-7 M2 yardstick: stone keeps coming (ACCEPTANCE M2).
# On ticks 21600-28800 (game days 150-200; day 200 begins at the last tick,
# so the 50 completed window days are 150..199) every seed 1-10 still brings
# stone into the store: the `--ticks 28800` metrics carry, per day row, the
# stone that arrived (quarry and deposits) and no window day is empty. The 10
# seeds run as parallel background jobs with `wait` and the wall time is
# recorded. Red until M2 closes. Headless, stub only; artifacts under
# /tmp/opencode; report to $(git rev-parse --git-dir)/openloop-evidence/G7M2.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G7M2.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g7m2
W=/tmp/opencode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

SEEDS="1 2 3 4 5 6 7 8 9 10"
T0=$(date +%s)
for s in $SEEDS; do
	( "$BIN" run --seed "$s" --ticks 28800 --metrics "$W/oe-g7m2-m-$s.json" \
		> "$W/oe-g7m2-out-$s.txt" 2>&1; echo $? > "$W/oe-g7m2-rc-$s" ) &
done
wait
T1=$(date +%s)
echo "wall: $((T1 - T0))s for 10 seeds x 28800 ticks in parallel" >> "$R"

for s in $SEEDS; do
	[ "$(cat "$W/oe-g7m2-rc-$s")" = "0" ] \
		|| { tail -3 "$W/oe-g7m2-out-$s.txt" | tee -a "$R"; die "seed $s: run failed (rc $(cat "$W/oe-g7m2-rc-$s"))"; }
	# Every completed window day (150..199) exists and brought stone in.
	jq -e '[.days[] | select(.day >= 150 and .day <= 199)]
		| length >= 50 and all(.[]; (.stone_arrived // -1) > 0)' \
		"$W/oe-g7m2-m-$s.json" >/dev/null 2>&1 \
		|| die "seed $s: a game day in 150-200 brought no stone into the store, or the day rows carry no stone arrivals (ACCEPTANCE M2)"
done
ok "seeds 1-10 @28800 ticks: every day 150-199 brings stone into the store (no empty stone day in the window)"

printf 'G7M2.sh: PASS (all checks)\n' | tee -a "$R"