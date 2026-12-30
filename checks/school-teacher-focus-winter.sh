#!/bin/sh
# checks/school-teacher-focus-winter.sh — on the first day of summer
# (a saving day) a teacher's focus line is just "teaching at the
# school", never "teaching at the school for winter" (fault 5: Nezo's
# panel, "teaching at the school for winter, food for 13 days in
# store"). The winter suffix belongs to jobs that bring food in;
# making tools does not get it either. A farmer keeps it.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestSchoolTeacherFocusNoWinterSuffix$' -count=1 -v > /tmp/opencode/school-teacher-focus-winter.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-teacher-focus-winter.log; exit 1; }
grep -q '^--- PASS: TestSchoolTeacherFocusNoWinterSuffix' /tmp/opencode/school-teacher-focus-winter.log || exit 1
echo "school-teacher-focus-winter: PASS"
