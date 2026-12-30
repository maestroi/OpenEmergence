#!/bin/sh
# checks/school-teacher.sh — GOAL outcome 4: there is a teacher. The
# teacher job is on offer only while a school stands and only to
# somebody who can write; with less than two days of food in store, or
# while a building burns, nobody goes. The AI hears of the job in one
# short line only when it is on offer, and the built-in brain sends
# somebody whenever there are pupils, an old person first. Over the
# twelve villages of TestSchoolOutcomes12/outcome4 a teacher teaches
# on at least 80% of the mornings with a school, pupils and food for
# two days, and is always somebody who can write.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestTeacherGating$|^TestNoSchoolWhenShortOrBurning$' -count=1 -v > /tmp/opencode/school-teacher-unit.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-teacher-unit.log; exit 1; }
for t in TestTeacherGating TestNoSchoolWhenShortOrBurning; do
	grep -q "^--- PASS: $t" /tmp/opencode/school-teacher-unit.log || exit 1
done
go test ./internal/llm -run '^TestTeacherChoice$' -count=1 -v > /tmp/opencode/school-teacher-llm.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-teacher-llm.log; exit 1; }
grep -q -- '--- PASS: TestTeacherChoice' /tmp/opencode/school-teacher-llm.log || exit 1
go test ./internal/sim -run '^TestSchoolOutcomes12/outcome4$' -count=1 -v > /tmp/opencode/school-teacher-test.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-teacher-test.log; exit 1; }
grep -q -- '--- PASS: TestSchoolOutcomes12/outcome4' /tmp/opencode/school-teacher-test.log || exit 1
echo "school-teacher: PASS"
