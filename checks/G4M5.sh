#!/bin/sh
# checks/G4M5.sh — goal-4 M5 yardstick: children are born (the visible
# lifecycle). GOAL "Families and births" / ACCEPTANCE M5 as superseded by
# TICKETS T2 (2026-12-22 goal change, PLAN §Rulings): the births proof is the
# prepared-village couple test — TestBirths builds a couple each scoring the
# other >=50 in a house with a free bed with >=2 food per villager and asserts
# a child plus the feed line `X and Y have a child: Z`. The run-level births
# legs (a day row births > 0, the feed `have a child` line) are dropped with
# T2 — the 30-day run does not need a birth. Kept lifecycle legs: the child
# rows in #villager-list (the map draws child_* since M3b, the list gets the
# child marker), the birth-rule unit gates TestBirths / TestStubChildNeverWork,
# the 4320-run's death-free thriving world (re-recorded per T3 item 5 / M9:
# GOAL 6 outcome 3 replaced the old seed-1 starvation-death promise) + the
# no-old-age death + pop <= 60 (GOAL Non-goals). Headless, no human action;
# artifacts under /tmp/opencode; report to $(git rev-parse --git-dir)/openloop-evidence/G4M5.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G4M5.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

# 1. Child rows in the villager list: the real web/app.js through oe-mapshot
#    against the fixture — every fixture child's name in the list and a
#    `child` marker on exactly the child rows (no marker on adults).
FX=checks/fixtures/g4-m5.json
node tools/oe-mapshot web/app.js "$FX" \
	| jq -e --rawfile fx "$FX" '
	  (.texts["villager-list"]) as $l
	  | ($fx | fromjson | [.villagers[] | select(.is_child) | .name]) as $cn
	  | ($cn | length) >= 1
	    and all($cn[]; ($l // "") | contains(.))
	    and ((($l // "") | [scan("child")] | length) == ($cn | length))' \
	|| die "villager-list lacks the child row(s) of $FX (GOAL 'Families and births': children are visible)"
ok "child rows: $(jq -rc '[.villagers[]|select(.is_child)|.name]|join(",")' "$FX") marked in #villager-list"

# 2. The birth rule stays pinned (GOAL "Families and births": couple ≥50 +
#    house bed + 2 food/villager + 3-day cooldown + cap 60 → a seed-named
#    child that eats, never works, grows up in 4 game days).
go test ./internal/sim -run 'TestBirths$' -count=1 -v 2>&1 | grep -q '^--- PASS' \
	|| die "TestBirths did not report PASS (GOAL 'Families and births' rule unpinned)"
go test ./internal/llm -run 'TestStubChildNeverWork$' -count=1 -v 2>&1 | grep -q '^--- PASS' \
	|| die "TestStubChildNeverWork did not report PASS (the stub must never set a child to work)"
ok "TestBirths + TestStubChildNeverWork gate green"

# 3. The 30-game-day stub run: the thriving default world is DEATH-FREE
#    (re-recorded per T3 item 5 / M9, 2026-12-25: the old leg demanded a
#    seed-1 starvation death line — a promise of the old way of choosing;
#    GOAL 6 outcome 3, "nobody starves in 30 game days", replaces it, and
#    the death REPORT content rides the ordinary test
#    TestG6M9DeathReportNamesDoingDistanceAndStore via ./verify.sh inside
#    G6M9.sh), no aging death, cap 60. The run feed prints deaths as
#    `Name: died (cause: was …)` (Name: action (reason)); the GOAL example
#    form `Tomas died: starved` is the serve feed, pinned by G3M5.sh and
#    the M3a fixture census.
BIN=/tmp/opencode/oe-g4-m5
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" run --seed 1 --ticks 4320 --metrics /tmp/opencode/g4-m5.json \
	>/tmp/opencode/g4-m5-run.log 2>&1 \
	|| { sed -n '1,5p' /tmp/opencode/g4-m5-run.log >> "$R"; die "run --ticks 4320 exited non-zero"; }
M=/tmp/opencode/g4-m5.json
jq -e '([.days[].deaths[]?] | length) == 0' "$M" >/dev/null \
	|| die "the thriving default world recorded a death (GOAL 6 outcome 3: nobody starves in 30 game days): $(jq -c '[.days[].deaths[]?]' "$M")"
jq -e '[.days[].deaths[]?.cause] | index("old age") == null' "$M" >/dev/null \
	|| die "an old-age death appeared (GOAL rules out aging deaths): $(jq -c '[.days[].deaths[]?.cause] | unique' "$M")"
jq -e '([.days[].population] | max) <= 60' "$M" >/dev/null \
	|| die "population passed the 60 cap: $(jq -c '[.days[].population] | max' "$M")"
ok "death-free thriving world (survivors $(sed -n 's/^survivors: //p' /tmp/opencode/g4-m5-run.log)), no old-age death, cap 60 held (max $(jq -c '[.days[].population] | max' "$M"))"

# The births proof itself is the prepared-village couple test the gate above
# runs (TestBirths: couple >=50 both ways + house bed + >=2 food/villager -> a
# child and the `have a child` feed line) — T2 moved it off the run, so no
# run-level births leg remains here.

printf 'G4M5.sh: PASS (all checks)\n' | tee -a "$R"