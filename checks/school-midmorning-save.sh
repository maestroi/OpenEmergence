#!/bin/sh
# checks/school-midmorning-save.sh — GOAL outcome 8, the school half:
# save, load and replay are exact with the rule on, also when saved in
# the middle of a school morning and with a child partly taught at
# home and partly at school. TestSchoolSavesMidMorning pins the
# counts in the save and the hash; TestSchoolSavesAndReplaysMidMorning
# plays a live village to such a morning and goes on 200 days.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestSchoolSavesMidMorning$|^TestSchoolSavesHomeProgress$' -count=1 -v > /tmp/opencode/school-midmorning-unit.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-midmorning-unit.log; exit 1; }
for t in TestSchoolSavesMidMorning TestSchoolSavesHomeProgress; do
	grep -q "^--- PASS: $t" /tmp/opencode/school-midmorning-unit.log || exit 1
done
go test ./internal/sim -run '^TestSchoolSavesAndReplaysMidMorning$' -count=1 -v > /tmp/opencode/school-midmorning-test.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-midmorning-test.log; exit 1; }
grep -q -- '--- PASS: TestSchoolSavesAndReplaysMidMorning' /tmp/opencode/school-midmorning-test.log || exit 1
echo "school-midmorning-save: PASS"
