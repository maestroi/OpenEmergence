#!/bin/sh
# checks/school-teacher-sleeps.sh — the teacher sleeps at home like
# the pupils: at nightfall it walks home, not to the school's door;
# asleep and rested at the school door at 02:40 it rises and walks
# home; asleep at home it stays asleep until 06:00; chosen as
# teacher in the morning it walks to the school; a teacher without
# a home or whose home burns sleeps where it stands; a save at
# 02:40 loads and goes on to the same state. TestSchoolOutcomes12/
# nights requires, at 02:40 with a school, the sleeping teacher
# with a done, unburning home to be within 6 squares of it on at
# least 95% of the nights seen (a teacher awake and walking home
# is on its way, not sleeping away).
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode
go test ./internal/sim -run '^TestSchoolTeacherSleeps' -count=1 -v > /tmp/opencode/school-teacher-sleeps-unit.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-teacher-sleeps-unit.log; exit 1; }
grep -q -- '--- PASS: TestSchoolTeacherSleepsAtHomeNightfall' /tmp/opencode/school-teacher-sleeps-unit.log || exit 1
go test ./internal/sim -run '^TestSchoolOutcomes12$/^nights$' -count=1 -v > /tmp/opencode/school-teacher-sleeps-outcomes.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-teacher-sleeps-outcomes.log; exit 1; }
grep -q -- '--- PASS: TestSchoolOutcomes12/nights' /tmp/opencode/school-teacher-sleeps-outcomes.log || exit 1
echo "school-teacher-sleeps: PASS"
