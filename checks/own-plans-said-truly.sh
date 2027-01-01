#!/bin/sh
# checks/own-plans-said-truly.sh — GOAL outcome 6 for part 3: the
# plan is said truly. The panel line, the feed, the life story and
# what people say about a plan all match the plan the person has:
# who, what, and how far. The sim tests pin that TalkPerson carries
# the plan's own numbers (the panel line and the talk facts agree)
# and that an ended plan is kept in the life story with the same
# other person and end the feed said; the llm tests pin that plan
# subjects come up in talk for all four kinds, that the built-in
# plan lines pass the truth check in played villages, and that a
# line claiming a level the plan does not have is refused; the
# server tests pin that the life story words every kind, reached
# and given up, and that ended plans from play show up in /api/life.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
R="$EV/own-plans-said-truly.txt"; : > "$R"
if ! go test ./internal/sim -run '^TestTalkPersonCarriesPlan$|^TestTeacherPlanLineSteps$|^TestLifeKeepsEndedPlan$' -count=1 -v > /tmp/opencode/own-plans-said-truly-sim.log 2>&1; then
	cat /tmp/opencode/own-plans-said-truly-sim.log >> "$R"
	exit 1
fi
if ! go test ./internal/llm -run '^TestPlanSubjectsComeUp$|^TestPlanTalkIsTrue$|^TestPlanTalkInPlayedVillagesIsTrue$|^TestReadTalkRefusesFalsePlan$' -count=1 -v > /tmp/opencode/own-plans-said-truly-llm.log 2>&1; then
	cat /tmp/opencode/own-plans-said-truly-llm.log >> "$R"
	exit 1
fi
if ! go test ./cmd/openemergence -run '^TestLifeStorySaysEndedPlans$|^TestLifeStoryKeepsPlansFromPlay$' -count=1 -v > /tmp/opencode/own-plans-said-truly-cmd.log 2>&1; then
	cat /tmp/opencode/own-plans-said-truly-cmd.log >> "$R"
	exit 1
fi
cat /tmp/opencode/own-plans-said-truly-sim.log /tmp/opencode/own-plans-said-truly-llm.log /tmp/opencode/own-plans-said-truly-cmd.log >> "$R"
echo "own-plans-said-truly: PASS"
