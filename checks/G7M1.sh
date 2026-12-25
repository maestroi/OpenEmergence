#!/bin/sh
# checks/G7M1.sh — goal-7 M1 yardstick: stone village lasts (ACCEPTANCE M1).
# `run --seed N --ticks 17280` ends as a stone village or a town for each of
# the seeds 1-10, 512, 612, 621 and 650 on the default map; the day-by-day
# report prints stage, quarry pits, workshops and tools; `--metrics F` writes
# them to F. The 14 seeds run as parallel background jobs with `wait` (serial
# would risk the 10m item limit; no threshold is lowered) and the wall time is
# recorded. Red until M1 closes. Headless, stub only; artifacts under
# /tmp/opencode; report to $(git rev-parse --git-dir)/openloop-evidence/G7M1.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G7M1.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g7m1
W=/tmp/opencode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

SEEDS="1 2 3 4 5 6 7 8 9 10 512 612 621 650"
T0=$(date +%s)
for s in $SEEDS; do
	( "$BIN" run --seed "$s" --ticks 17280 --metrics "$W/oe-g7m1-m-$s.json" \
		> "$W/oe-g7m1-out-$s.txt" 2>&1; echo $? > "$W/oe-g7m1-rc-$s" ) &
done
wait
T1=$(date +%s)
echo "wall: $((T1 - T0))s for 14 seeds x 17280 ticks in parallel" >> "$R"

for s in $SEEDS; do
	[ "$(cat "$W/oe-g7m1-rc-$s")" = "0" ] \
		|| { tail -3 "$W/oe-g7m1-out-$s.txt" | tee -a "$R"; die "seed $s: run failed (rc $(cat "$W/oe-g7m1-rc-$s"))"; }
	o="$W/oe-g7m1-out-$s.txt"
	grep -qE '^stage: (stone village|town)$' "$o" \
		|| die "seed $s: the report's stage line is not 'stone village' or 'town' (ACCEPTANCE M1: the stone village lasts)"
	grep -qE '^quarry pits: [0-9]+$' "$o" || die "seed $s: the report carries no 'quarry pits: N' line (GOAL 'How a person uses it')"
	grep -qE '^workshops: [0-9]+$' "$o" || die "seed $s: the report carries no 'workshops: N' line (GOAL 'How a person uses it')"
	grep -qE '^tools: [0-9]+$' "$o" || die "seed $s: the report carries no 'tools: N' line (GOAL 'How a person uses it')"
	jq -e '(.stage == "stone village" or .stage == "town") and (.quarry_pits | type == "number") and (.workshops | type == "number") and (.tools | type == "number")' \
		"$W/oe-g7m1-m-$s.json" >/dev/null 2>&1 \
		|| die "seed $s: --metrics F does not carry stage/quarry_pits/workshops/tools (ACCEPTANCE M1)"
done
ok "seeds 1-10, 512, 612, 621, 650 @17280 ticks: every run ends a stone village or a town; the report and --metrics carry stage, quarry pits, workshops and tools"

printf 'G7M1.sh: PASS (all checks)\n' | tee -a "$R"