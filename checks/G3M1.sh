#!/bin/sh
# checks/G3M1.sh — goal-3 M1 yardstick: headless stub planning (GOAL outcomes
# 1+2, ACCEPTANCE M1). run --seed 1 --ticks 1440 --metrics m.json exits 0 with
# asks averaging <=80 per game day and classes counting plan step/routine/
# decision/fallback, most daytime actions plan steps or routines; 10000 ticks
# end all 10 alive; the ask/routine/plan-step rules pass as sim unit tests with
# no model anywhere (literal names — the false-green-proof gate). Red until M1
# closes. Headless, no human action; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G3M1.txt.
# Re-recorded 2026-12-25 (done-gate part 3, per the CHECKS.md retirement of
# the old plan gate entry): the run legs pin the pre-T3a ask-driven world via
# --rules (shifts 0 / storehouse_cap 100 / catch_fish 1 — the pin
# TestM4FullMilestone and the G3M4 share legs ride). On the rules-less default
# world the jobs engine counts plan_step 0 (T3 item 1) and 10000 ticks end at
# 60 alive (GOAL outcome 4: the village grows), so those clauses can never
# hold there; no assertion changed.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G3M1.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g3-m1
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

# The old ask-driven world the M1 contract was recorded on (T3a: the
# rules-less default world lives by thriving.json; the jobs engine counts
# plan_step 0 and grows past the 10-villager stock).
printf '%s\n' '{"rules":[{"name":"shifts","value":0},{"name":"storehouse_cap","value":100},{"name":"catch_fish","value":1},{"name":"layout","value":0}]}' \
	> /tmp/opencode/oe-g3-m1-oldworld.json

# GOAL outcome 1: <=80 asks per game day; outcome 2: classes counted, most
# daytime actions are plan steps or routines (not single decisions).
"$BIN" run --seed 1 --ticks 1440 --villagers 10 --rules /tmp/opencode/oe-g3-m1-oldworld.json \
	--metrics /tmp/opencode/g3-m1.json \
	>/tmp/opencode/g3-m1-run.log 2>&1 \
	|| { sed -n '1,5p' /tmp/opencode/g3-m1-run.log >> "$R"; die "run --ticks 1440 exited non-zero"; }
grep -q "^seed 1$" /tmp/opencode/g3-m1-run.log || die "run did not print 'seed 1'"
grep -q "^survivors:" /tmp/opencode/g3-m1-run.log || die "run did not print 'survivors:'"
M=/tmp/opencode/g3-m1.json
jq -e '.asks | has("decision") and has("plan") and has("total") and has("per_day")' "$M" >/dev/null \
	|| { sed -n '1,5p' "$M" >> "$R"; die "metrics lack asks:{decision,plan,total,per_day}"; }
jq -e '.asks.total > 0 and .asks.per_day <= 80' "$M" >/dev/null \
	|| die "asks per game day over the 80 cap (GOAL outcome 1): $(jq -c '.asks' "$M")"
jq -e '.classes | has("plan_step") and has("routine") and has("decision") and has("fallback")' "$M" >/dev/null \
	|| { sed -n '1,5p' "$M" >> "$R"; die "metrics lack classes:{plan_step,routine,decision,fallback}"; }
jq -e '.classes.plan_step > 0' "$M" >/dev/null || die "no plan-step actions counted"
jq -e '(.classes.plan_step + .classes.routine) > (.classes.decision + .classes.fallback)' "$M" >/dev/null \
	|| die "plan steps + routines do not outnumber decisions + fallbacks (GOAL outcome 2): $(jq -c '.classes' "$M")"
ok "run 1440: asks $(jq -c '.asks' "$M"), classes $(jq -c '.classes' "$M") — <=80/day, plan+routine majority"

# GOAL outcome 1: all 10 villagers still alive after 10000 ticks.
"$BIN" run --seed 1 --ticks 10000 --villagers 10 --rules /tmp/opencode/oe-g3-m1-oldworld.json \
	>/tmp/opencode/g3-m1-10k.log 2>&1 \
	|| { sed -n '1,5p' /tmp/opencode/g3-m1-10k.log >> "$R"; die "run --ticks 10000 exited non-zero"; }
grep -q "^survivors: 10$" /tmp/opencode/g3-m1-10k.log \
	|| die "not all 10 alive at 10000 ticks: $(grep '^survivors:' /tmp/opencode/g3-m1-10k.log)"
ok "run 10000: survivors: 10"

# The ask rules and routine rules as sim unit tests (PLAN Contracts literal
# names; the -v ^--- PASS guard fails an empty test set).
go test ./internal/sim -run 'TestPlanSteps|TestAskRules|TestRoutineRules' \
	-v -count=1 >/tmp/opencode/g3-m1-sim.log 2>&1
for t in TestPlanSteps TestAskRules TestRoutineRules; do
	grep -q -- "--- PASS: $t" /tmp/opencode/g3-m1-sim.log \
		|| { sed -n '1,8p' /tmp/opencode/g3-m1-sim.log >> "$R"; \
		     die "go test sim: $t missing or not passing"; }
done
ok "sim unit gates: TestPlanSteps TestAskRules TestRoutineRules"

printf 'G3M1.sh: PASS (all checks)\n' | tee -a "$R"
