#!/bin/sh
# checks/G4M1.sh — goal-4 M1 yardstick: the village survives (T2 outcome 1).
# TICKETS T2 (2026-12-22 goal change; supersedes GOAL outcome 1's numbers where
# they disagree — GOAL.md itself is never edited): `run --seed 1 --ticks 4320
# --metrics m.json` (stub, 30 game days) runs to the end with >=15 of the 20
# villagers alive and >=1 house built; starvation deaths are allowed and are
# reported with their cause; the metrics day rows keep the GOAL columns —
# per game day: population, births, deaths with cause, storehouse stock
# {food,wood,stone,fish}, buildings {house,storehouse,fishing_hut,farm_plot,
# open_sites} and villagers per job. sim TestVillageWorld pins the new-world
# contract (20 villagers, one storehouse with 20 food + 10 wood, no houses —
# literal name, the false-green-proof gate). Headless, no human action;
# artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G4M1.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G4M1.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g4-m1

# The new-world contract as a sim unit test (PLAN Contracts literal name).
go test ./internal/sim -run 'TestVillageWorld$' -count=1 -v \
	>/tmp/opencode/g4-m1-sim.log 2>&1 \
	|| { sed -n '1,8p' /tmp/opencode/g4-m1-sim.log >> "$R"; die "go test sim: TestVillageWorld missing or not passing"; }
grep -q -- '--- PASS: TestVillageWorld' /tmp/opencode/g4-m1-sim.log \
	|| die "go test sim: TestVillageWorld did not report PASS"
ok "sim unit gate: TestVillageWorld"

# T2 outcome 1: the 30-game-day stub run runs to the end.
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" run --seed 1 --ticks 4320 --metrics /tmp/opencode/g4-m1.json \
	>/tmp/opencode/g4-m1-run.log 2>&1 \
	|| { sed -n '1,5p' /tmp/opencode/g4-m1-run.log >> "$R"; die "run --ticks 4320 exited non-zero"; }
grep -q "^seed 1$" /tmp/opencode/g4-m1-run.log || die "run did not print 'seed 1'"
M=/tmp/opencode/g4-m1.json

# The day rows keep the GOAL outcome-1 columns (reference: GOAL "Success looks
# like" 1 and the PLAN metrics contract — never this program's own output).
jq -e '.days | length > 0 and all(.[];
	has("population") and has("births") and has("deaths")
	and (.stock | has("food") and has("wood") and has("stone") and has("fish"))
	and (.buildings | has("house") and has("storehouse") and has("fishing_hut")
	              and has("farm_plot") and has("open_sites"))
	and (.jobs | has("woodcutter") and has("quarrier") and has("fisher")
	           and has("farmer") and has("builder") and has("hauler") and has("none")))' \
	"$M" >/dev/null \
	|| { sed -n '1,5p' "$M" >> "$R"; die "metrics day rows lack the GOAL outcome-1 columns (population/births/deaths/stock/buildings/jobs)"; }
ok "metrics day rows: population, births, deaths, stock, buildings, jobs"

# T2: starvation deaths are allowed, but every reported death carries its cause.
jq -e '[.days[].deaths[]? | select(.cause == null or .cause == "")] | length == 0' "$M" >/dev/null \
	|| die "a reported death carries no cause (T2: deaths are reported with their cause): $(jq -c '[.days[].deaths[]? | select(.cause == null or .cause == "")]' "$M")"
ok "deaths reported with cause ($(jq -c '[.days[].deaths[]? | .cause] | unique' "$M") on the run's days)"

# T2: at least 1 house built.
jq -e '([.days[].buildings.house] | max) >= 1' "$M" >/dev/null \
	|| die "fewer than 1 house built: $(jq -c '[.days[].buildings.house] | max' "$M")"
# T2: at least 15 of the 20 villagers alive at the end (run's own output).
sv=$(sed -n 's/^survivors: //p' /tmp/opencode/g4-m1-run.log)
[ -n "$sv" ] && [ "$sv" -ge 15 ] 2>/dev/null \
	|| die "run did not end with survivors >= 15 of 20 (got '${sv}')"
ok "30 game days: runs to the end, survivors $sv >= 15, houses $(jq -c '[.days[].buildings.house] | max' "$M") >= 1"

printf 'G4M1.sh: PASS (all checks)\n' | tee -a "$R"