#!/bin/sh
# checks/school-pupil-sleeps.sh — pupils sleep at home, not at the
# school's door: at nightfall a pupil walks home, a pupil asleep at
# home stays asleep until 06:00, and a pupil who fell asleep away
# from home rises overnight once rested and walks home, so the
# 06:00 walk to the school starts from home (seed 1, day 160, 02:40:
# nine pupils used to sleep in the open at the school door).
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode
go test ./internal/sim -run '^TestSchoolPupilSleepsAtHome$' -count=1 -v > /tmp/opencode/school-pupil-sleeps.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-pupil-sleeps.log; exit 1; }
grep -q '^--- PASS: TestSchoolPupilSleepsAtHome' /tmp/opencode/school-pupil-sleeps.log || exit 1
echo "school-pupil-sleeps: PASS"
