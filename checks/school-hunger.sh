#!/bin/sh
# checks/school-hunger.sh — routine villagers eat from the store before
# hunger passes 90: the unit tests pin a villager below the day's eat
# line, far from a full store, turning round for a meal, and a
# well-fed villager keeping its walk. The live leg then serves the
# day-180 seed-1 save and polls /api/state for 288 ticks at 16x,
# failing if anyone is above hunger 90 while food_days >= 2.
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode

go test ./internal/sim -run '^TestSchoolHunger' -count=1 -v \
	> /tmp/opencode/school-hunger-unit.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-hunger-unit.log; exit 1; }
grep -q -- '--- PASS: TestSchoolHungerRoutineWalkInterrupted' /tmp/opencode/school-hunger-unit.log || exit 1
grep -q -- '--- PASS: TestSchoolHungerWellFedWalkKeepsGoing' /tmp/opencode/school-hunger-unit.log || exit 1

BIN=${BIN:-/tmp/opencode/oe}
if [ ! -x "$BIN" ]; then
	go build -o /tmp/opencode/oe-school-hunger ./cmd/openemergence || exit 1
	BIN=/tmp/opencode/oe-school-hunger
fi

"$BIN" run --seed 1 --ticks 25980 --llm stub \
	--save /tmp/opencode/school-hunger-day180.json >/tmp/opencode/school-hunger-run.log 2>&1 \
	|| { tail -n 20 /tmp/opencode/school-hunger-run.log; exit 1; }

cat > /tmp/opencode/school-hunger-assert.sh <<'EOF'
#!/bin/sh
set -u
curl -sf -X POST "$OE_PROBE_URL/api/speed" -d "16" >/dev/null || exit 1
seen=0
for _ in $(seq 1 600); do
	curl -sf "$OE_PROBE_URL/api/state" > /tmp/opencode/school-hunger-state.json || exit 1
	tick=$(jq -r '.tick' /tmp/opencode/school-hunger-state.json)
	fails=$(jq -r '
		if (.food_days // 0) >= 2 then
			[.villagers[] | select(.hunger > 90) | "\(.name) \(.hunger)"]
		else [] end | join(", ")' /tmp/opencode/school-hunger-state.json)
	if [ -n "$fails" ]; then
		echo "FAIL: hunger >90 beside $(jq -r '.food_days' /tmp/opencode/school-hunger-state.json) days at tick $tick: $fails"
		exit 1
	fi
	seen=$((seen + 1))
	if [ "$tick" -ge $((25980 + 288)) ]; then
		break
	fi
	sleep 0.1
done
tick=$(jq -r '.tick' /tmp/opencode/school-hunger-state.json)
[ "$tick" -ge $((25980 + 288)) ] || { echo "FAIL: only reached tick $tick after $seen polls, want at least $((25980 + 288))"; exit 1; }
echo "live serve --load: no hunger >90 with food_days >= 2 over ticks 25980-$tick ($seen polls)"
EOF
tools/oe-probe "$BIN" serve --load /tmp/opencode/school-hunger-day180.json \
	--port 8961 --llm stub -- /tmp/opencode/school-hunger-assert.sh || exit 1

echo "school-hunger: PASS"
