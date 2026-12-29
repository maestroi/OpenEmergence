#!/bin/sh
# checks/school-breakfast.sh — pupils and the teacher eat before school:
# whoever would pass hunger 90 before noon eats first (from the
# storehouse, or berries when the store is empty), then walks to the
# school's door for lessons from 8:00 to 12:00 — even with the school
# closed. The unit tests pin the pupil, the teacher, a participant at
# eat_relief with a closed school, an empty store and a save on the
# walk; TestSchoolOutcomes12/breakfast requires, at 10:00 with the
# school open, at least one pupil seen and at most 2% above hunger 90.
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode
go test ./internal/sim -run '^TestSchoolBreakfast' -count=1 -v > /tmp/opencode/school-breakfast-unit.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-breakfast-unit.log; exit 1; }
grep -q -- '--- PASS: TestSchoolBreakfastPupilEatsThenSchool' /tmp/opencode/school-breakfast-unit.log || exit 1
grep -q -- '--- PASS: TestSchoolBreakfastClosedSchoolAtReliefEats' /tmp/opencode/school-breakfast-unit.log || exit 1
go test ./internal/sim -run '^TestSchoolOutcomes12$/^breakfast$' -count=1 -v > /tmp/opencode/school-breakfast-outcomes.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-breakfast-outcomes.log; exit 1; }
grep -q -- '--- PASS: TestSchoolOutcomes12/breakfast' /tmp/opencode/school-breakfast-outcomes.log || exit 1
echo "school-breakfast: PASS"
