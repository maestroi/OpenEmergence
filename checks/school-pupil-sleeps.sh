#!/bin/sh
# checks/school-pupil-sleeps.sh — a pupil who falls asleep or meets
# nightfall away from home walks to the school's door and sleeps there,
# like the teacher, so the morning finds it at the door however far home
# is (seed 11's Fonia slept 35 steps from the school and reached the
# door at 11:00, under the two hours a morning needs).
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestSchoolPupilSleepsAtSchool$' -count=1 -v > /tmp/opencode/school-pupil-sleeps.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-pupil-sleeps.log; exit 1; }
grep -q '^--- PASS: TestSchoolPupilSleepsAtSchool' /tmp/opencode/school-pupil-sleeps.log || exit 1
echo "school-pupil-sleeps: PASS"
