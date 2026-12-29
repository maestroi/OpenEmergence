#!/bin/sh
# checks/school-pupil-focus.sh — a pupil standing at the school's door
# in the morning has a focus line about being at school, not
# "playing: a child plays" (fault 4: Fonia at the school, 10:00,
# "Now · school" with the reason "playing: a child plays, food for
# 11 days in store"). The same child after noon still plays.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestSchoolPupilFocusAtSchool$' -count=1 -v > /tmp/opencode/school-pupil-focus.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-pupil-focus.log; exit 1; }
grep -q '^--- PASS: TestSchoolPupilFocusAtSchool' /tmp/opencode/school-pupil-focus.log || exit 1
echo "school-pupil-focus: PASS"
