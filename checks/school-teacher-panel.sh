#!/bin/sh
# checks/school-teacher-panel.sh — the teacher's panel names its
# pupils: SchoolPupils (only today's teacher, while a school stands —
# not after it dies, the school burns, somebody else teaches the next
# morning, or the rule goes off), the afternoon focus line, and Gives,
# plus the panel line and "teachers 1 of 1" through tools/oe-mapshot.
# Go tests only.
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode
go test ./internal/sim -run '^TestSchoolPupilsOfTeacher$' -count=1 -v > /tmp/opencode/school-pupils.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-pupils.log; exit 1; }
grep -q '^--- PASS: TestSchoolPupilsOfTeacher' /tmp/opencode/school-pupils.log || exit 1
go test ./cmd/openemergence -run '^TestSchoolTeacherPanel$' -count=1 -v > /tmp/opencode/school-teacher-panel.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-teacher-panel.log; exit 1; }
grep -q '^--- PASS: TestSchoolTeacherPanel' /tmp/opencode/school-teacher-panel.log || exit 1
echo "school-teacher-panel: PASS"
