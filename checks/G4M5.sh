#!/bin/sh
# checks/G4M5.sh — goal-4 M5 yardstick: children are born (the visible
# lifecycle). GOAL "Families and births" / ACCEPTANCE M5, restored 2026-12-22
# (M5b; the 2026-12-21 "structurally unreachable" retirement is withdrawn,
# PLAN §Rulings — the withdrawn ceiling missed the GOAL-permitted ways, so the
# run-level legs are back). The run legs are the births clause on the seed-1
# 4320 run: a day row carries births > 0 and the feed prints a `have a child`
# line — red until M1's banked stock opens the birth gate and the house beds
# take families; beside the landed legs (the child rows in #villager-list —
# the map draws child_* since M3b, the list gets the child marker; the
# birth-rule unit pins TestBirths / TestStubChildNeverWork; the feed's
# `died: starved` line; the 4320-run's no-old-age death + pop ≤ 60 — GOAL
# Non-goals). Headless, no human action; artifacts under /tmp/opencode; report
# to $(git rev-parse --git-dir)/openloop-evidence/G4M5.txt.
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

# 3. The 30-game-day stub run: the feed's death line, no aging death, cap 60.
#    The run feed prints deaths as `Tomas: died (starved)` (Name: action
#    (reason)); the GOAL example form `Tomas died: starved` is the serve
#    feed, pinned by G3M5.sh and the M3a fixture census.
BIN=/tmp/opencode/oe-g4-m5
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" run --seed 1 --ticks 4320 --metrics /tmp/opencode/g4-m5.json \
	>/tmp/opencode/g4-m5-run.log 2>&1 \
	|| { sed -n '1,5p' /tmp/opencode/g4-m5-run.log >> "$R"; die "run --ticks 4320 exited non-zero"; }
M=/tmp/opencode/g4-m5.json
grep -q "died (starved)" /tmp/opencode/g4-m5-run.log \
	|| die "the feed never printed a starvation death line (GOAL: deaths are caused, \`Tomas died: starved\`)"
jq -e '[.days[].deaths[]?.cause] | index("old age") == null' "$M" >/dev/null \
	|| die "an old-age death appeared (GOAL rules out aging deaths): $(jq -c '[.days[].deaths[]?.cause] | unique' "$M")"
jq -e '([.days[].population] | max) <= 60' "$M" >/dev/null \
	|| die "population passed the 60 cap: $(jq -c '[.days[].population] | max' "$M")"
ok "feed starvation death line, no old-age death, cap 60 held (max $(jq -c '[.days[].population] | max' "$M"), $(sed -n 's/^survivors: //p' /tmp/opencode/g4-m5-run.log | sed 's/^/survivors /'))"

# 4. GOAL "Families and births" births clause on the same run (restored
#    2026-12-22, M5b): a day row carries births > 0 and the feed prints the
#    `have a child` line ("Ana and Oskar have a child: Lio", main.go's birth
#    event). Red until M1's banked stock opens the birth gate and the house
#    beds take families (PLAN §Rulings 2026-12-22).
jq -e 'any(.days[]; .births > 0)' "$M" >/dev/null \
	|| die "no day row carries births > 0 (GOAL 'Families and births'; red until M1 opens the birth gate); max births/day $(jq '[.days[].births] | max' "$M")"
grep -q "have a child" /tmp/opencode/g4-m5-run.log \
	|| die "the feed never printed a \`have a child\` line (GOAL 'Families and births'; red until M1's run carries births)"
ok "births land on the run: a day row with births > 0, the feed's \`have a child\` line"

printf 'G4M5.sh: PASS (all checks)\n' | tee -a "$R"