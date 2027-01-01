#!/bin/sh
# checks/own-plans-panel-why.sh — the panel line says why a person
# wants its plan, and states the wish only once. The unit tests pin
# that a plan begun with a "why" that only repeats the wish keeps a
# reason read off the world instead (a trade it likes, a close death,
# the children who need a teacher), that the panel line drops a
# restating why, and that the built-in brain's plan "why" is a
# reason. The live leg serves seed 1 and checks every own_plan line
# in /api/state: at least four " · "-separated parts, a "day N", and
# a last part that is not a "wants to ..." restatement of the wish.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/own-plans-panel-why.txt"; : > "$R"
go test ./internal/sim -run '^TestOwnPlanWhyIsAReason$' -count=1 -v > /tmp/opencode/own-plans-panel-why-sim.log 2>&1 \
	|| { cat /tmp/opencode/own-plans-panel-why-sim.log >> "$R"; exit 1; }
grep -q '^--- PASS: TestOwnPlanWhyIsAReason' /tmp/opencode/own-plans-panel-why-sim.log || exit 1
go test ./internal/llm -run '^TestStubPlanWhyIsAReasonNotTheWish$' -count=1 -v > /tmp/opencode/own-plans-panel-why-llm.log 2>&1 \
	|| { cat /tmp/opencode/own-plans-panel-why-llm.log >> "$R"; exit 1; }
grep -q '^--- PASS: TestStubPlanWhyIsAReasonNotTheWish' /tmp/opencode/own-plans-panel-why-llm.log || exit 1
go build -o /tmp/opencode/oe-own-plans-panel-why ./cmd/openemergence || exit 1
/tmp/opencode/oe-own-plans-panel-why serve --seed 1 --port 8951 --llm stub --day 1s > /tmp/opencode/own-plans-panel-why-serve.log 2>&1 &
SERVE=$!
trap 'kill $SERVE 2>/dev/null || true' EXIT INT TERM
i=0
until curl -sf http://localhost:8951/api/state > /tmp/opencode/own-plans-panel-why-state.json; do
	i=$((i + 1))
	if [ "$i" -ge 50 ]; then
		echo "FAIL: serve did not answer" >> "$R"
		exit 1
	fi
	sleep 0.2
done
# Plans first begin a few days in, so wait for them instead of
# pausing on the fresh village at tick 0.
i=0
until python3 -c 'import json,sys; d=json.load(open("/tmp/opencode/own-plans-panel-why-state.json")); sys.exit(0 if sum(1 for v in d.get("villagers",[]) if v.get("own_plan")) >= 5 else 1)'; do
	i=$((i + 1))
	if [ "$i" -ge 60 ]; then
		echo "FAIL: no plan lines in /api/state after waiting" >> "$R"
		exit 1
	fi
	sleep 0.5
	curl -sf http://localhost:8951/api/state > /tmp/opencode/own-plans-panel-why-state.json || exit 1
done
curl -sf -X POST http://localhost:8951/api/pause > /dev/null || exit 1
curl -sf http://localhost:8951/api/state > /tmp/opencode/own-plans-panel-why-state.json || exit 1
kill $SERVE 2>/dev/null || true
wait $SERVE 2>/dev/null || true
trap - EXIT INT TERM
python3 - <<'EOF' >> "$R" || exit 1
import json, re, sys
state = json.load(open("/tmp/opencode/own-plans-panel-why-state.json"))
plans = [(v["name"], v["own_plan"]) for v in state.get("villagers", []) if v.get("own_plan")]
if len(plans) < 5:
    print(f"FAIL: only {len(plans)} plan lines in /api/state; the live leg would pass vacuously")
    sys.exit(1)
for name, line in plans:
    parts = line.split(" · ")
    if len(parts) < 4 or not re.search(r"day \d+", line):
        print(f"FAIL: {name} plan line {line!r} lacks parts or a day")
        sys.exit(1)
    if parts[-1].lower().startswith("wants to"):
        print(f"FAIL: {name} plan line {line!r} ends by restating the wish")
        sys.exit(1)
print(f"live seed 1: {len(plans)} plan lines, every one with a reason and the wish stated once")
EOF
cat /tmp/opencode/own-plans-panel-why-sim.log /tmp/opencode/own-plans-panel-why-llm.log >> "$R"
echo "own-plans-panel-why: PASS"
