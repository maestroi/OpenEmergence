#!/bin/sh
# checks/school-teacher-focus.sh — the panel line names the chosen job
# for teacher and toolmaker too: a teacher's reason is about teaching
# at the school, not "building the house" from the open-sites rung.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestSchoolFocusNamesTeacherAndToolmaker$' -count=1 -v > /tmp/opencode/school-teacher-focus.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-teacher-focus.log; exit 1; }
grep -q '^--- PASS: TestSchoolFocusNamesTeacherAndToolmaker' /tmp/opencode/school-teacher-focus.log || exit 1
echo "school-teacher-focus: PASS"
