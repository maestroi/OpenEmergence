#!/bin/sh
# checks/school-pupil-sleeps.sh — pupils sleep at home, not at the
# school's door: at nightfall a pupil walks home, a pupil asleep
# before 04:00 stays asleep, and a rested pupil rises at 04:00 and
# walks to the school, so a far home still reaches the door by 8:00
# (seed 1, day 160, 02:40: nine pupils used to sleep in the open at
# the school door).
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode
go test ./internal/sim -run '^TestSchoolPupilSleepsAtHome$' -count=1 -v > /tmp/opencode/school-pupil-sleeps.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-pupil-sleeps.log; exit 1; }
grep -q '^--- PASS: TestSchoolPupilSleepsAtHome' /tmp/opencode/school-pupil-sleeps.log || exit 1
echo "school-pupil-sleeps: PASS"
