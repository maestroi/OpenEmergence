#!/bin/sh
# checks/G4M2.sh — goal-4 M2 yardstick: jobs shift with need. GOAL outcome 2 /
# ACCEPTANCE M2, restored 2026-12-22 (M2b; the 2026-12-21 "structurally empty
# >5" rewrite is withdrawn, PLAN §Rulings — GOAL's own numbers are back: fish
# as food L26 is uncapped and a second storehouse L36 lifts the cap to 200).
# The run legs are outcome 2's own clauses on the seed-1 4320 run: every job
# held by someone on some day; a day with food/pop > 5 (the plentiful class)
# exists and fisher+farmer's share is smaller there than on the <2-days-of-food
# (scarce) days — red until M1's surplus carries a plentiful day; plus the five
# landed legs (the M1 ratchet guards, fisher+farmer largest on the average day,
# the village state in the model's user message). sim TestJobsByNeed pins the
# need rule (literal name, the false-green-proof gate). Headless, no human
# action; artifacts under /tmp/opencode; report to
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

# The model's user message carries the village state (GOAL outcome 2's message
# clause): the fake-model capture test, the ^--- PASS guard failing on builds
# (PLAN Contracts: the gate idiom).
go test ./internal/llm -run 'TestVillageStateInUserMessage$' -count=1 -v \
	>/tmp/opencode/g4-m2-msg.log 2>&1 \
	|| { sed -n '1,8p' /tmp/opencode/g4-m2-msg.log >> "$R"; die "go test llm: TestVillageStateInUserMessage missing or not passing"; }
grep -q -- '--- PASS: TestVillageStateInUserMessage' /tmp/opencode/g4-m2-msg.log \
	|| die "go test llm: TestVillageStateInUserMessage did not report PASS"
ok "llm unit gate: TestVillageStateInUserMessage"

# The same outcome-1 run GOAL outcome 2 refers to ("in the same run").
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" run --seed 1 --ticks 4320 --metrics /tmp/opencode/g4-m2.json \
	>/tmp/opencode/g4-m2-run.log 2>&1 \
	|| { sed -n '1,5p' /tmp/opencode/g4-m2-run.log >> "$R"; die "run --ticks 4320 exited non-zero"; }
M=/tmp/opencode/g4-m2.json

# The M1 ratchet guards on the same run: the survivors floor (never below the
# goal-3 baseline 16, PLAN §Rulings) and the house by day 20 (the
# TestHouseFinishesByDay20InStockRun guard's run leg).
sv=$(sed -n 's/^survivors: //p' /tmp/opencode/g4-m2-run.log)
[ -n "$sv" ] && [ "$sv" -ge 16 ] 2>/dev/null \
	|| die "survivors ratchet: below the 16 floor (got '${sv}')"
jq -e '[range(0;20) as $i | select(.days[$i].buildings.house > 0)] | length > 0' "$M" >/dev/null \
	|| die "house ratchet: no house by day 20 (M1 guard)"
ok "M1 ratchet guards: survivors $sv >= 16, house by day 20"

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

# Fisher+farmer is the largest job group on the run's average day — kept as a
# regression floor (weak-check note 5) beside the restored GOAL comparison below.
jq -e '
	([.days[] | (.jobs.fisher + .jobs.farmer)] | add / length) as $ff |
	$ff > ([.days[].jobs.woodcutter] | add / length) and
	$ff > ([.days[].jobs.quarrier] | add / length) and
	$ff > ([.days[].jobs.builder] | add / length) and
	$ff > ([.days[].jobs.hauler] | add / length)' "$M" >/dev/null \
	|| die "fisher+farmer is not the largest job group on the average day (GOAL outcome 2); $(jq -c '{ff: ([.days[] | (.jobs.fisher + .jobs.farmer)] | add/length), w: ([.days[].jobs.woodcutter]|add/length), q: ([.days[].jobs.quarrier]|add/length), b: ([.days[].jobs.builder]|add/length), h: ([.days[].jobs.hauler]|add/length)}' "$M")"
ok "fisher+farmer is the largest job group on the run's average day"

# GOAL outcome 2's own comparison (restored 2026-12-22, M2b): a day with
# food/pop > 5 (the plentiful class) exists — reachable only with M1's surplus
# + the second storehouse's cap — and fisher+farmer's share is smaller there
# than on the <2-days-of-food (scarce) days. Red until M1's run carries a
# plentiful day.
jq -e 'any(.days[]; .population > 0 and (.stock.food / .population) > 5)' "$M" >/dev/null \
	|| die "no day with food/pop > 5 exists (GOAL outcome 2's plentiful class; red until M1's surplus + second storehouse); max food/pop $(jq '[.days[] | select(.population > 0) | (.stock.food / .population)] | max' "$M")"
jq -e 'any(.days[]; .population > 0 and (.stock.food / .population) < 2)' "$M" >/dev/null \
	|| die "no day with food/pop < 2 exists (GOAL outcome 2's scarce class — the comparison has no other side)"
pl=$(jq -c '[.days[] | select(.population > 0 and (.stock.food / .population) > 5) | (.jobs.fisher + .jobs.farmer) / .population]' "$M")
sc=$(jq -c '[.days[] | select(.population > 0 and (.stock.food / .population) < 2) | (.jobs.fisher + .jobs.farmer) / .population]' "$M")
jq -e -n --argjson pl "$pl" --argjson sc "$sc" \
	'($pl | add / length) < ($sc | add / length)' >/dev/null \
	|| die "fisher+farmer share is not smaller on the plentiful (>5) days than on the scarce (<2-days-food) days (GOAL outcome 2); plentiful avg $(printf '%s' "$pl" | jq 'add/length'), scarce avg $(printf '%s' "$sc" | jq 'add/length')"
ok "plentiful/scarce comparison: a food/pop > 5 day exists, fisher+farmer share lower there"

printf 'G4M2.sh: PASS (all checks)\n' | tee -a "$R"