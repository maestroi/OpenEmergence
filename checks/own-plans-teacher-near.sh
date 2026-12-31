#!/bin/sh
# checks/own-plans-teacher-near.sh — GOAL outcomes 1, 3 and 9 for
# part 2: the other two kinds of plan. The sim tests pin that the
# teacher plan is offered (learning to write first for a non-writer),
# begins, is reached by a counted morning, and is given up when the
# school burns down; that a live-near plan is offered for a parent
# and a close friend, begins, is reached only within
# own_plans_near squares, and moves a holder (with a partner and
# small children) at midnight into a free place — never when there
# is none within reach; that all four kinds begin in real runs;
# and that a save taken on the day of a move loads and continues
# exactly.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/own-plans-teacher-near.txt"; : > "$R"
if ! go test ./internal/sim -run '^TestTeacherCandidates$|^TestTeacherApplyAndEnds$|^TestTeacherPlanLine$|^TestNearCandidates$|^TestNearApplyEndsAndLine$|^TestPlanMoveSingle$|^TestPlanMoveCoupleWithChild$|^TestPlanMoveNoFreePlace$|^TestSaveOnMoveDay$|^TestOwnPlansPart2KindsBegin$' -count=1 -v > /tmp/opencode/own-plans-teacher-near.log 2>&1; then
	cat /tmp/opencode/own-plans-teacher-near.log >> "$R"
	exit 1
fi
cat /tmp/opencode/own-plans-teacher-near.log >> "$R"
echo "own-plans-teacher-near: PASS"
