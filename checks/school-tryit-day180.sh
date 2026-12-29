#!/bin/sh
# checks/school-tryit-day180.sh — TRY-IT step 4 as written: the day-180
# save at 10:00 (tick 25980), served and paused, shows Uana teaching
# and Dkezi able to write. The old guide saved at day 170 midnight and
# named Oskar (dead on day 165) and Nezo, who was asleep at midnight
# and fishing at 10:00.
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode
go build -o /tmp/opencode/oe-school-tryit ./cmd/openemergence || exit 1
/tmp/opencode/oe-school-tryit run --seed 1 --ticks 25980 --llm stub \
	--save /tmp/opencode/school-tryit-day180.json >/tmp/opencode/school-tryit-day180-run.log 2>&1 \
	|| { tail -n 20 /tmp/opencode/school-tryit-day180-run.log; exit 1; }
cat > /tmp/opencode/school-tryit-day180-assert.sh <<'EOF'
#!/bin/sh
set -u
curl -sf -X POST "$OE_PROBE_URL/api/pause" >/dev/null || exit 1
curl -sf "$OE_PROBE_URL/api/state" > /tmp/opencode/school-tryit-day180-state.json || exit 1
jq -e '.tick == 25980' /tmp/opencode/school-tryit-day180-state.json >/dev/null \
	|| { echo "FAIL: day-180 10:00 save is not tick 25980"; exit 1; }
jq -e '.villagers[] | select(.name == "Uana") | .action == "teach" and .job == "teacher" and .can_write and .focus.short == "teacher" and (.focus.full | startswith("teacher: teaching at the school"))' /tmp/opencode/school-tryit-day180-state.json >/dev/null \
	|| { echo "FAIL: Uana is not teaching at 10:00"; exit 1; }
jq -e '.villagers[] | select(.name == "Dkezi") | .can_write and .focus.short == "school"' /tmp/opencode/school-tryit-day180-state.json >/dev/null \
	|| { echo "FAIL: Dkezi does not show can write / school at 10:00"; exit 1; }

EOF
bash tools/oe-probe /tmp/opencode/oe-school-tryit serve --load /tmp/opencode/school-tryit-day180.json --port 8951 --llm stub -- /tmp/opencode/school-tryit-day180-assert.sh || exit 1
grep -q '25980' TRY-IT.md || { echo "FAIL: TRY-IT does not save at day 180 10:00 (tick 25980)"; exit 1; }
grep -q 'Uana' TRY-IT.md || { echo "FAIL: TRY-IT does not name the living teacher Uana"; exit 1; }

echo "school-tryit-day180: PASS"
