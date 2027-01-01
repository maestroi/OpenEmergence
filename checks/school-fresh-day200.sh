#!/bin/sh
# checks/school-fresh-day200.sh — a fresh seed's day 200 must keep its
# pupils awake through the morning lesson (08:00-12:00), like the day-180
# seed-1 leg in checks/school-pupil-asleep.sh. Play a fresh seed (42)
# with default rules to 28800 ticks (day 200, midnight), serve it paused
# with `serve --load` through tools/oe-probe, then play at 16x for a
# full day from midnight and poll /api/state. Fail on any pupil
# (is_child with a school action or a school lesson) with action
# `sleep` at tod 48-71, and fail if no poll ever sees a pupil in that
# window (so the leg cannot pass vacuously). Hunger is out of scope
# here: the hunger checks' world is the seed-1 days.
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode

BIN=${BIN:-/tmp/opencode/oe}
if [ ! -x "$BIN" ]; then
	go build -o /tmp/opencode/oe-school-fresh-day200 ./cmd/openemergence || exit 1
	BIN=/tmp/opencode/oe-school-fresh-day200
fi

# The seed-42 day-200 village is the world from before own plans:
# pin own_plans 0 (GOAL.md "Done means" for older fixed-seed checks;
# own_plans 1 builds no archive or school by day 200, so there is
# no pupil in the morning window at all).
printf '{"rules":[{"name":"own_plans","value":0}]}\n' > /tmp/opencode/school-fresh-day200-own0.json
"$BIN" run --seed 42 --ticks 28800 --llm stub --rules /tmp/opencode/school-fresh-day200-own0.json \
	--save /tmp/opencode/school-fresh-day200.json >/tmp/opencode/school-fresh-day200-run.log 2>&1 \
	|| { tail -n 20 /tmp/opencode/school-fresh-day200-run.log; exit 1; }

cat > /tmp/opencode/school-fresh-day200-assert.sh <<'EOF'
#!/bin/sh
set -u
# Pause as soon as the server answers, before the morning window, so
# the poll starts from midnight (tick 28800).
curl -sf -X POST "$OE_PROBE_URL/api/pause" >/dev/null || exit 1
curl -sf "$OE_PROBE_URL/api/state" > /tmp/opencode/school-fresh-day200-state.json || exit 1
tick=$(jq -r '.tick' /tmp/opencode/school-fresh-day200-state.json)
if [ "$tick" -lt 28800 ] || [ "$tick" -ge $((28800 + 48)) ]; then
	echo "FAIL: not paused before the morning window: tick $tick, want 28800-$((28800 + 47))"
	exit 1
fi
curl -sf -X POST "$OE_PROBE_URL/api/speed" -d "16" >/dev/null || exit 1
curl -sf -X POST "$OE_PROBE_URL/api/play" >/dev/null || exit 1
saw_window=0
polls=0
for _ in $(seq 1 2000); do
	curl -sf "$OE_PROBE_URL/api/state" > /tmp/opencode/school-fresh-day200-state.json || exit 1
	tick=$(jq -r '.tick' /tmp/opencode/school-fresh-day200-state.json)
	polls=$((polls + 1))
	tod=$((tick % 144))
	if [ "$tod" -ge 48 ] && [ "$tod" -lt 72 ]; then
		if jq -e '[.villagers[] | select(.is_child and ((.school != null) or (.action == "school")))] | length > 0' /tmp/opencode/school-fresh-day200-state.json >/dev/null; then
			saw_window=1
		fi
		fails=$(jq -r '
			[.villagers[] | select(.is_child and ((.school != null) or (.action == "school")) and .action == "sleep")
				| "\(.name) energy=\(.energy) hunger=\(.hunger) at \(.x),\(.y)"]
			| join(", ")' /tmp/opencode/school-fresh-day200-state.json)
		if [ -n "$fails" ]; then
			echo "FAIL: pupil asleep 08:00-12:00 at tick $tick (tod $tod): $fails"
			exit 1
		fi
	fi
	if [ "$tick" -ge $((28800 + 144)) ]; then
		break
	fi
	sleep 0.1
done
tick=$(jq -r '.tick' /tmp/opencode/school-fresh-day200-state.json)
[ "$tick" -ge $((28800 + 144)) ] || { echo "FAIL: only reached tick $tick after $polls polls, want at least $((28800 + 144))"; exit 1; }
[ "$saw_window" = 1 ] || { echo "FAIL: no poll saw a pupil in the 08:00-12:00 window over ticks 28800-$tick"; exit 1; }
echo "live serve --load: no pupil asleep 08:00-12:00 over a full day from tick 28800 to $tick ($polls polls)"
EOF
tools/oe-probe "$BIN" serve --load /tmp/opencode/school-fresh-day200.json \
	--port 8970 --llm stub -- /tmp/opencode/school-fresh-day200-assert.sh || exit 1

echo "school-fresh-day200: PASS"
