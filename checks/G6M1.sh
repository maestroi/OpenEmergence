#!/bin/sh
# checks/G6M1.sh — goal-6 M1 yardstick: sweep runs many settings (ACCEPTANCE
# M1 + GOAL outcome 1). `sweep --rules rules.json --vary FILE --seeds 1-20
# --ticks 4320 --llm stub` finishes the 200 runs (10 settings x 20 seeds) in
# one command, one row per setting, best first, columns: seeds meeting target,
# starved, starved-with-food-in-store, houses, births, final population,
# failed seeds; --out writes the full table as CSV; the default job pool is
# half the cores (--jobs N changes it); parallel >=3x faster than --jobs 1;
# every row identical to a single `run` with that seed and those rules.
# Contract pinned here (CHECKS.md goal-6 section): stderr carries a startup
# line `sweep: settings=N seeds=M runs=R jobs=J` and one per-seed line per
# (setting, seed) `<name> seed <S>: alive=A starved=X starved_food=Y
# houses=H births=B births_by_day=<per-game-day csv> run=<ok|fail>`; stdout is
# the table only; CSV header is exactly
# setting,met_target,starved,starved_food_in_store,houses,births,final_pop,failed_seeds.
# A seed meets target when its run ends with alive>=N, houses>=H, births>=B —
# the setting's own "target", defaulting to GOAL outcome 4's {25,3,1}.
# Calibration (PLAN §Rulings M1 runtime): the full 200-run leg runs on --jobs 8
# to fit the 10m item limit and records its wall time; the >=3x leg measures
# the same 200-run shape at 144 ticks (parallel efficiency is tick-independent);
# the half-core default is asserted from the startup line, not by timing.
# Red until M1 closes. Headless, stub only; artifacts under /tmp/opencode;
# report to $(git rev-parse --git-dir)/openloop-evidence/G6M1.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G6M1.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g6m1
W=/tmp/opencode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

CORES=$(nproc)
HALF=$((CORES / 2)); [ "$HALF" -ge 1 ] || HALF=1

printf '[{"name":"one","rules":{},"target":{"alive":17,"houses":0,"births":0}}]\n' > "$W/oe-g6m1-one.json"
printf '[{"name":"a","rules":{"eat_relief":20}},{"name":"b","rules":{"eat_relief":60}},{"name":"c","rules":{"chop_wood":1}},{"name":"d","rules":{"chop_wood":4}},{"name":"e","rules":{"house_beds":2}},{"name":"f","rules":{"house_beds":8}},{"name":"g","rules":{"carry_cap":5}},{"name":"h","rules":{"carry_cap":25}},{"name":"i","rules":{"storehouse_cap":50}},{"name":"j","rules":{"storehouse_cap":500}}]\n' > "$W/oe-g6m1-ten.json"
"$BIN" rules > "$W/oe-g6m1-rules.json" || die "rules command failed"

# 1. The default job pool is half the computer's cores.
"$BIN" sweep --vary "$W/oe-g6m1-one.json" --seeds 1-1 --ticks 1 --llm stub \
	> "$W/oe-g6m1-start.out" 2> "$W/oe-g6m1-start.err" \
	|| die "sweep refused the basic invocation (rc $?)"
grep -q "jobs=$HALF" "$W/oe-g6m1-start.err" \
	|| die "sweep's default job pool is not half the cores (want jobs=$HALF on $CORES cores): $(cat "$W/oe-g6m1-start.err")"
ok "the default job pool is half the cores (jobs=$HALF)"

# 2. Every row identical to a single `run` with that seed and those rules.
"$BIN" sweep --vary "$W/oe-g6m1-one.json" --seeds 1-3 --ticks 4320 --llm stub \
	--jobs 3 --out "$W/oe-g6m1-eq.csv" > "$W/oe-g6m1-eq.out" 2> "$W/oe-g6m1-eq.err" \
	|| die "the equivalence sweep failed (rc $?)"
met=0
fsexp=""
for S in 1 2 3; do
	"$BIN" run --seed "$S" --ticks 4320 --metrics "$W/oe-g6m1-m$S.json" > "$W/oe-g6m1-r$S.log" 2>&1 \
		|| die "run --seed $S failed"
	line=$(grep "^one seed $S: " "$W/oe-g6m1-eq.err") || die "sweep printed no per-seed line for seed $S"
	sa=$(printf '%s' "$line" | sed 's/.*alive=\([0-9]*\) .*/\1/')
	sh=$(printf '%s' "$line" | sed 's/.*houses=\([0-9]*\) births=.*/\1/')
	sb=$(printf '%s' "$line" | sed 's/.*births=\([0-9]*\) births_by_day=.*/\1/')
	sr=$(printf '%s' "$line" | sed 's/.*run=\([a-z]*\)$/\1/')
	[ "$sr" = "ok" ] || die "seed $S failed inside the sweep"
	read ra rh rb <<EOF
$(python3 -c 'import json,sys;d=json.load(open(sys.argv[1]));days=d["days"];last=days[-1];print(last["population"],last["buildings"]["house"],sum(x["births"] for x in days))' "$W/oe-g6m1-m$S.json")
EOF
	[ "$sa" = "$ra" ] || die "seed $S: sweep alive=$sa, a single run ends $ra — rows are not the run's"
	[ "$sh" = "$rh" ] || die "seed $S: sweep houses=$sh, a single run ends $rh"
	[ "$sb" = "$rb" ] || die "seed $S: sweep births=$sb, a single run ends $rb"
	if [ "$sa" -ge 17 ] && [ "$sh" -ge 0 ] && [ "$sb" -ge 0 ]; then met=$((met + 1)); else fsexp="${fsexp:+$fsexp;}$S"; fi
done
mt=$(awk -F, 'NR==2{print $2}' "$W/oe-g6m1-eq.csv")
fs=$(awk -F, 'NR==2{print $8}' "$W/oe-g6m1-eq.csv")
[ "$mt" = "$met" ] || die "the row says $mt seeds met target, the three single runs meet $met"
[ "$fs" = "$fsexp" ] || die "the row lists failed seeds '$fs', the per-seed lines miss [$fsexp]"
ok "every sweep row equals the single runs with that seed and rules ($met met target)"

# 3. Side by side is at least 3x as fast as --jobs 1 (same 200-run shape).
t1s=$(date +%s%N)
"$BIN" sweep --vary "$W/oe-g6m1-ten.json" --seeds 1-20 --ticks 144 --llm stub --jobs 1 \
	> /dev/null 2>&1 || die "the --jobs 1 sweep failed"
t1e=$(date +%s%N)
tps=$(date +%s%N)
"$BIN" sweep --vary "$W/oe-g6m1-ten.json" --seeds 1-20 --ticks 144 --llm stub --jobs "$HALF" \
	> /dev/null 2>&1 || die "the parallel sweep failed"
tpe=$(date +%s%N)
t1=$((t1e - t1s)); tp=$((tpe - tps))
[ $((t1 * 10)) -ge $((tp * 30)) ] \
	|| die "parallel is only $((t1 / 1000000))ms vs $((tp / 1000000))ms serial — under the 3x floor (ACCEPTANCE M1)"
ok "200 runs side by side: $((t1 / 1000000))ms vs $((tp / 1000000))ms serial (>=3x)"

# 4. The full 200-run sweep on the job pool, best first, with the CSV.
"$BIN" rules > /dev/null 2>&1
wall=$(date +%s%N)
"$BIN" sweep --rules "$W/oe-g6m1-rules.json" --vary "$W/oe-g6m1-ten.json" \
	--seeds 1-20 --ticks 4320 --llm stub --jobs 8 \
	--out "$W/oe-g6m1-full.csv" > "$W/oe-g6m1-full.out" 2> "$W/oe-g6m1-full.err" \
	|| die "the 200-run sweep failed (rc $?)"
walle=$(( $(date +%s%N) - wall ))
ok "200 runs of 4320 ticks in one sweep: $((walle / 1000000000))s on 8 jobs"
head -1 "$W/oe-g6m1-full.csv" | grep -qxF 'setting,met_target,starved,starved_food_in_store,houses,births,final_pop,failed_seeds' \
	|| die "--out is not the full table CSV (header: $(head -1 "$W/oe-g6m1-full.csv"))"
[ "$(wc -l < "$W/oe-g6m1-full.csv")" = "11" ] \
	|| die "--out holds $(wc -l < "$W/oe-g6m1-full.csv") lines, want header + 10 settings"
awk -F, 'NR>1{print $2}' "$W/oe-g6m1-full.csv" | sort -nr -c \
	|| die "the table is not best first (met target descends)"
for name in a b c d e f g h i j; do
	fsexp=""; nmiss=0
	for S in $(seq 1 20); do
		line=$(grep "^$name seed $S: " "$W/oe-g6m1-full.err") || die "no per-seed line for setting $name seed $S"
		sa=$(printf '%s' "$line" | sed 's/.*alive=\([0-9]*\) .*/\1/')
		sh=$(printf '%s' "$line" | sed 's/.*houses=\([0-9]*\) births=.*/\1/')
		sb=$(printf '%s' "$line" | sed 's/.*births=\([0-9]*\) births_by_day=.*/\1/')
		if [ "$sa" -lt 25 ] || [ "$sh" -lt 3 ] || [ "$sb" -lt 1 ]; then fsexp="${fsexp:+$fsexp;}$S"; nmiss=$((nmiss + 1)); fi
	done
	mt=$(awk -F, -v n="$name" '$1==n{print $2}' "$W/oe-g6m1-full.csv")
	fs=$(awk -F, -v n="$name" '$1==n{print $8}' "$W/oe-g6m1-full.csv")
	[ "$mt" = "$((20 - nmiss))" ] || die "setting $name says $mt seeds met target, the per-seed lines miss $nmiss of 20"
	[ "$fs" = "$fsexp" ] || die "setting $name lists failed seeds '$fs', the per-seed lines miss [$fsexp]"
done
[ "$(wc -l < "$W/oe-g6m1-full.out")" = "11" ] || die "stdout is not the table (10 rows + header)"
grep -q 'births' "$W/oe-g6m1-full.out" || die "stdout lacks the births column"
ok "one row per setting, best first, failed_seeds names every seed that missed the target, CSV + table agree"

printf 'G6M1.sh: PASS (all checks)\n' | tee -a "$R"
