#!/bin/sh
# checks/fire-old-villages.sh — goal-9 M14's check, verbatim: a test
# named TestFireOldVillages must exist and pass. It pins that a new
# world has `disasters` 2, that switching it off in the middle of a
# fire leaves everything whole, and that toggles and new harsh
# worlds (seeds 1-3, level 3) replay exactly. The old-release and
# stripped-snapshot legs it once carried went with old-save support
# (783b2f5); the name stays, as goals/09-openemergence-goal-9-fire-and/
# PLAN.md's M14 check still asks for it by name.
set -u
cd "$(dirname "$0")/.." || exit 1
if go test ./internal/sim -run '^TestFireOldVillages$' -count=1 -v 2>&1 \
	| grep -q '^--- PASS: TestFireOldVillages'; then
	echo "PASS: TestFireOldVillages"
else
	echo "FAIL: TestFireOldVillages did not report PASS"
	exit 1
fi
