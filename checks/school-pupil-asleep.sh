#!/bin/sh
# checks/school-pupil-asleep.sh — a pupil must not sleep through the
# morning lesson (08:00-12:00): a pupil asleep at the school's door
# wakes at 08:00 and a tired pupil at the door stands for the lesson,
# instead of napping until energy 70 (seen live on seed 1, day 180 at
# 10:00: a pupil asleep at the school with energy 34 and hunger 68).
# The unit test pins the door, home and teacher cases; the live leg
# then serves the day-180 seed-1 save and polls /api/state for 288
# ticks at 16x (through the next morning), failing on any pupil
# asleep in the 08:00-12:00 window, and failing if no poll ever sees
# a pupil in that window (so the leg cannot pass vacuously).
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode

go test ./internal/sim -run '^TestSchoolPupilAsleepAtSchool$' -count=1 -v \
	> /tmp/opencode/school-pupil-asleep-unit.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-pupil-asleep-unit.log; exit 1; }
grep -q -- '--- PASS: TestSchoolPupilAsleepAtSchool' /tmp/opencode/school-pupil-asleep-unit.log || exit 1

BIN=${BIN:-/tmp/opencode/oe}
if [ ! -x "$BIN" ]; then
	go build -o /tmp/opencode/oe-school-pupil-asleep ./cmd/openemergence || exit 1
	BIN=/tmp/opencode/oe-school-pupil-asleep
fi

# The day-180 village is the world from before own plans: pin
# own_plans 0, as GOAL.md "Done means" says for older fixed-seed
# checks (own_plans 1 moves the school and no pupil is in the
# 08:00-12:00 window at all).
printf '{"rules":[{"name":"own_plans","value":0}]}' > /tmp/opencode/school-pupil-asleep-own0.json
"$BIN" run --seed 1 --ticks 30300 --llm stub --rules /tmp/opencode/school-pupil-asleep-own0.json \
	--save /tmp/opencode/school-pupil-asleep-day180.json >/tmp/opencode/school-pupil-asleep-run.log 2>&1 \
	|| { tail -n 20 /tmp/opencode/school-pupil-asleep-run.log; exit 1; }

cat > /tmp/opencode/school-pupil-asleep-assert.sh <<'EOF'
#!/bin/sh
set -u
curl -sf -X POST "$OE_PROBE_URL/api/speed" -d "16" >/dev/null || exit 1
saw_window=0
for _ in $(seq 1 600); do
	curl -sf "$OE_PROBE_URL/api/state" > /tmp/opencode/school-pupil-asleep-state.json || exit 1
	tick=$(jq -r '.tick' /tmp/opencode/school-pupil-asleep-state.json)
	tod=$((tick % 144))
	if [ "$tod" -ge 48 ] && [ "$tod" -lt 72 ]; then
		if jq -e '[.villagers[] | select(.is_child and (.school != null))] | length > 0' /tmp/opencode/school-pupil-asleep-state.json >/dev/null; then
			saw_window=1
		fi
		fails=$(jq -r '
			[.villagers[] | select(.is_child and (.school != null) and .action == "sleep")
				| "\(.name) energy=\(.energy) hunger=\(.hunger) at \(.x),\(.y)"]
			| join(", ")' /tmp/opencode/school-pupil-asleep-state.json)
		if [ -n "$fails" ]; then
			echo "FAIL: pupil asleep 08:00-12:00 at tick $tick (tod $tod): $fails"
			exit 1
		fi
	fi
	if [ "$tick" -ge $((30300 + 288)) ]; then
		break
	fi
	sleep 0.1
done
tick=$(jq -r '.tick' /tmp/opencode/school-pupil-asleep-state.json)
[ "$tick" -ge $((30300 + 288)) ] || { echo "FAIL: only reached tick $tick, want at least $((30300 + 288))"; exit 1; }
[ "$saw_window" = 1 ] || { echo "FAIL: no poll saw a pupil in the 08:00-12:00 window over ticks 30300-$tick"; exit 1; }
echo "live serve --load: no pupil asleep 08:00-12:00 over ticks 30300-$tick"
EOF
tools/oe-probe "$BIN" serve --load /tmp/opencode/school-pupil-asleep-day180.json \
	--port 8962 --llm stub -- /tmp/opencode/school-pupil-asleep-assert.sh || exit 1

echo "school-pupil-asleep: PASS"
