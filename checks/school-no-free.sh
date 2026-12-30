#!/bin/sh
# checks/school-no-free.sh — GOAL outcome 2, in full: nobody knows how
# to write for free. A child can write only after 10 mornings at school,
# 30 days with somebody who can write at home, or the same in a mix;
# nobody is born with it. The unit tests pin the turns; the twelve
# villages of TestSchoolOutcomes12/outcome2 pin it over 400 days.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestSchoolHomeLearningThirtyDays$|^TestSchoolMorningNeedsBoth$|^TestSchoolTenMorningsTeachWriting$|^TestSchoolMorningsRuleTeachesWriting$|^TestSchoolMorningAndHomeAddUp$' -count=1 -v > /tmp/opencode/school-no-free-unit.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-no-free-unit.log; exit 1; }
for t in TestSchoolHomeLearningThirtyDays TestSchoolMorningNeedsBoth TestSchoolTenMorningsTeachWriting TestSchoolMorningsRuleTeachesWriting TestSchoolMorningAndHomeAddUp; do
	grep -q "^--- PASS: $t" /tmp/opencode/school-no-free-unit.log || exit 1
done
go test ./internal/sim -run '^TestSchoolOutcomes12/outcome2$' -count=1 -v > /tmp/opencode/school-no-free-test.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-no-free-test.log; exit 1; }
grep -q -- '--- PASS: TestSchoolOutcomes12/outcome2' /tmp/opencode/school-no-free-test.log || exit 1
echo "school-no-free: PASS"
