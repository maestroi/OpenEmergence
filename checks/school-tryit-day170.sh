#!/bin/sh
# checks/school-tryit-day170.sh — TRY-IT step 4 as written: the day-170
# save at 10:00 (tick 24540), served and paused, shows Nezo teaching
# and Dkezi able to write. At midnight (tick 24480) Nezo was asleep
# and Oskar, whom the old guide named, was already dead (day 165).
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode
go build -o /tmp/opencode/oe-school-tryit ./cmd/openemergence || exit 1
/tmp/opencode/oe-school-tryit run --seed 1 --ticks 24540 --llm stub \
	--save /tmp/opencode/school-tryit-day170.json >/tmp/opencode/school-tryit-day170-run.log 2>&1 \
	|| { tail -n 20 /tmp/opencode/school-tryit-day170-run.log; exit 1; }
cat > /tmp/opencode/school-tryit-day170-assert.sh <<'EOF'
#!/bin/sh
set -u
curl -sf -X POST "$OE_PROBE_URL/api/pause" >/dev/null || exit 1
curl -sf "$OE_PROBE_URL/api/state" > /tmp/opencode/school-tryit-day170-state.json || exit 1
jq -e '.tick == 24540' /tmp/opencode/school-tryit-day170-state.json >/dev/null \
	|| { echo "FAIL: day-170 10:00 save is not tick 24540"; exit 1; }
jq -e '.villagers[] | select(.name == "Nezo") | .action == "teach" and .job == "teacher" and .can_write and .focus.short == "teacher" and (.focus.full | startswith("teacher: teaching at the school"))' /tmp/opencode/school-tryit-day170-state.json >/dev/null \
	|| { echo "FAIL: Nezo is not teaching at 10:00"; exit 1; }
jq -e '.villagers[] | select(.name == "Dkezi") | .can_write and .focus.short == "school"' /tmp/opencode/school-tryit-day170-state.json >/dev/null \
	|| { echo "FAIL: Dkezi does not show can write / school at 10:00"; exit 1; }
jq -e '.villagers[] | select(.name == "Oskar") | .action == "grave" and (.focus.full | startswith("gone: died on day 165"))' /tmp/opencode/school-tryit-day170-state.json >/dev/null \
	|| { echo "FAIL: Oskar is not the dead example the guide must not name"; exit 1; }
EOF
bash tools/oe-probe /tmp/opencode/oe-school-tryit serve --load /tmp/opencode/school-tryit-day170.json --port 8951 --llm stub -- /tmp/opencode/school-tryit-day170-assert.sh || exit 1
grep -q '24540' TRY-IT.md || { echo "FAIL: TRY-IT does not save at day 170 10:00 (tick 24540)"; exit 1; }
grep -q 'Nezo' TRY-IT.md || { echo "FAIL: TRY-IT does not name the living teacher Nezo"; exit 1; }
if grep -q 'Press \*\*Oskar\*\*' TRY-IT.md; then
	echo "FAIL: TRY-IT still sends the reader to Oskar, who died on day 165"
	exit 1
fi
echo "school-tryit-day170: PASS"
