#!/bin/sh
# checks/G4M2.sh — goal-4 M2 yardstick: jobs shift with need. GOAL outcome 2 /
# ACCEPTANCE M2: villagers name their job in the day plan (woodcutter,
# quarrier, fisher, farmer, builder, hauler, none); in the outcome-1 run every
# job is held by someone on some day, and on days when the storehouse holds
# less than 2 days of food (stock.food < 2 per villager) more villagers
# fish+farm than on days when it holds more than 5 (stock.food > 5 per
# villager) — the stub chooses by need. sim TestJobsByNeed pins the rule
# (literal name, the false-green-proof gate). Red until M2 closes. Headless,
# no human action; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G4M2.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G4M2.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g4-m2

# The need rule as a sim unit test (PLAN Contracts literal name).
go test ./internal/sim -run 'TestJobsByNeed$' -count=1 -v \
	>/tmp/opencode/g4-m2-sim.log 2>&1 \
	|| { sed -n '1,8p' /tmp/opencode/g4-m2-sim.log >> "$R"; die "go test sim: TestJobsByNeed missing or not passing"; }
grep -q -- '--- PASS: TestJobsByNeed' /tmp/opencode/g4-m2-sim.log \
	|| die "go test sim: TestJobsByNeed did not report PASS"
ok "sim unit gate: TestJobsByNeed"

# The same outcome-1 run GOAL outcome 2 refers to ("in the same run").
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" run --seed 1 --ticks 4320 --metrics /tmp/opencode/g4-m2.json \
	>/tmp/opencode/g4-m2-run.log 2>&1 \
	|| { sed -n '1,5p' /tmp/opencode/g4-m2-run.log >> "$R"; die "run --ticks 4320 exited non-zero"; }
M=/tmp/opencode/g4-m2.json

# Every job is held by someone on some day (the six work jobs; "none" is the
# absence of a job, held by definition whenever a villager names none).
jq -e 'all(.days[]; .jobs | has("woodcutter") and has("quarrier") and has("fisher")
	and has("farmer") and has("builder") and has("hauler") and has("none"))' "$M" >/dev/null \
	|| die "day rows lack the full job map (GOAL outcome 2)"
for j in woodcutter quarrier fisher farmer builder hauler; do
	jq -e "any(.days[]; .jobs.$j > 0)" "$M" >/dev/null \
		|| die "job $j is held by nobody on any day (GOAL outcome 2)"
done
ok "every job held by someone on some day"

# The need rule on the run's own days: food per villager < 2 (scarce) vs > 5
# (plentiful); more villagers fish+farm on scarce days than on plentiful ones.
jq -e '
	([.days[] | select(.population > 0 and (.stock.food / .population) < 2)] | length) as $low |
	([.days[] | select(.population > 0 and (.stock.food / .population) > 5)] | length) as $high |
	$low > 0 and $high > 0
	and (([.days[] | select(.population > 0 and (.stock.food / .population) < 2)
	      | (.jobs.fisher + .jobs.farmer)] | add / length)
	     > ([.days[] | select(.population > 0 and (.stock.food / .population) > 5)
	      | (.jobs.fisher + .jobs.farmer)] | add / length))' "$M" >/dev/null \
	|| die "jobs do not shift with need (GOAL outcome 2): scarce(fisher+farmer) must exceed plentiful; $(jq -c '[.days[] | {f:.stock.food, p:.population, fi:.jobs.fisher, fa:.jobs.farmer}]' "$M" | head -c 400)"
ok "fisher+farmer rise when storehouse food < 2/villager vs > 5/villager"

printf 'G4M2.sh: PASS (all checks)\n' | tee -a "$R"