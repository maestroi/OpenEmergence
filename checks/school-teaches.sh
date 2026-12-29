#!/bin/sh
# checks/school-teaches.sh — GOAL outcome 3: school works. A morning
# counts only when child and teacher both stood at the school's door
# for two hours or more; ten mornings teach writing, then a job up to
# level 2. Over the twelve villages of TestSchoolOutcomes12/outcome3,
# at least 80% of the children whose second half of childhood a school
# stood for can write when grown up, and at least half in each village.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestSchoolMorningCountsTwoHours$|^TestSchoolTenMorningsTeachWriting$|^TestSchoolTeachesJobAfterWriting$|^TestSchoolMorningAndHomeAddUp$' -count=1 -v > /tmp/opencode/school-teaches-unit.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-teaches-unit.log; exit 1; }
for t in TestSchoolMorningCountsTwoHours TestSchoolTenMorningsTeachWriting TestSchoolTeachesJobAfterWriting TestSchoolMorningAndHomeAddUp; do
	grep -q "^--- PASS: $t" /tmp/opencode/school-teaches-unit.log || exit 1
done
go test ./internal/sim -run '^TestSchoolOutcomes12/outcome3$' -count=1 -v > /tmp/opencode/school-teaches-test.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-teaches-test.log; exit 1; }
grep -q -- '--- PASS: TestSchoolOutcomes12/outcome3' /tmp/opencode/school-teaches-test.log || exit 1
echo "school-teaches: PASS"
