#!/bin/sh
# checks/school-pupil-focus-hungry.sh — a hungry pupil at the school's
# door (seed 1, day 160, 10:00, all nine pupils) has a school focus
# line, not "hungry (...): walking to the storehouse", and a hungry
# teacher teaching likewise. Red before the fix: the hunger rung ran
# before the school rung.
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode
go test ./internal/sim -run '^TestSchoolFocusHungryAtSchool$' -count=1 -v > /tmp/opencode/school-pupil-focus-hungry.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-pupil-focus-hungry.log; exit 1; }
grep -q '^--- PASS: TestSchoolFocusHungryAtSchool' /tmp/opencode/school-pupil-focus-hungry.log || exit 1
echo "school-pupil-focus-hungry: PASS"
