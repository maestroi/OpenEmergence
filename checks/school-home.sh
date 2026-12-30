#!/bin/sh
# checks/school-home.sh — GOAL outcome 2, the home half: a child learns to
# write at home in 30 days from a parent or an old grandparent who can
# write, never for free, and the panel says "Learns to write from Mira ·
# 7 of 30 days" and "can write". Go tests only.
set -u
cd "$(dirname "$0")/.." || exit 1
out=$(go test ./internal/sim -run '^TestSchoolHomeLearningThirtyDays$|^TestSchoolHomeTeacherIsParentOrOldGrandparent$|^TestSchoolMidnightTurnLearns$|^TestSchoolOffChildStillLearnsForFree$' -count=1 -v 2>&1) || exit 1
printf '%s\n' "$out"
for t in TestSchoolHomeLearningThirtyDays TestSchoolHomeTeacherIsParentOrOldGrandparent TestSchoolMidnightTurnLearns TestSchoolOffChildStillLearnsForFree; do
	printf '%s\n' "$out" | grep -q "^--- PASS: $t" || exit 1
done
go test ./cmd/openemergence -run '^TestSchoolHomePanelLine$' -count=1 -v 2>&1 | grep -q '^--- PASS: TestSchoolHomePanelLine' || exit 1
echo "school-home: PASS"
