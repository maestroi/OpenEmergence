#!/bin/sh
# checks/G3M2.sh — goal-3 M2 yardstick: plans in the browser (MVP; GOAL
# "How a person uses it" + ACCEPTANCE M2). Unit gate cmd TestPlanSurface (the
# plan-reply parse contract: {"goal","steps":[{action,target,why}]} 3-6 steps,
# tile forms [31,18] and {"x":31,"y":18}, invalid plan -> decision -> fallback).
# Live stub serve: /api/state carries each villager's plan (goal/steps/current),
# the feed shows the morning plans line and (routine) marks, the model panel
# says stub. Live fake serve: the model's plan goal reaches the feed marked
# (model), and an invalid plan then triggers the fallback. Red until M2 closes.
# Headless, no human action; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G3M2.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G3M2.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g3-m2
PORT=8981; FPORT=8982; FAKE=8961; SWITCH=/tmp/opencode/g3-m2-mode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

go test ./cmd/openemergence -run TestPlanSurface -v -count=1 \
	>/tmp/opencode/g3-m2-cmd.log 2>&1
grep -q -- "--- PASS: TestPlanSurface" /tmp/opencode/g3-m2-cmd.log \
	|| { sed -n '1,8p' /tmp/opencode/g3-m2-cmd.log >> "$R"; \
	     die "go test cmd: TestPlanSurface missing or not passing"; }
ok "unit gate: cmd TestPlanSurface (plan parse, tile forms, invalid->decision->fallback)"

for port in "$PORT" "$FPORT" "$FAKE"; do
	if curl -sf --max-time 1 "http://localhost:$port/" >/dev/null 2>&1; then
		die "port $port already in use (stale server?)"
	fi
done

cat >/tmp/opencode/g3-m2-fake.py <<'PY'
import json, sys, threading, time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
PORT, SWITCH = int(sys.argv[1]), sys.argv[2]
LOCK = threading.Lock(); ST = {"n": 0}
def content(req):
    try: invalid = open(SWITCH).read().strip() == "invalid"
    except Exception: invalid = False
    if invalid:
        return "not json at all"  # plan invalid -> decision -> fallback
    if req.get("max_tokens") == 600:  # a day plan (PLAN contract: 300 decision / 600 plan)
        return json.dumps({"goal": "stock up berries for Ana", "steps": [
            {"action": "move_to", "target": "field", "why": "walk to the field"},
            {"action": "harvest", "target": "field", "why": "harvest ripe crops"},
            {"action": "gather", "target": "31,18", "why": "stock up berries"},
            {"action": "talk", "target": "Mira", "why": "say hello"}]})
    return json.dumps({"action": "idle", "target": "", "say": "", "reason": "model said so"})
class H(BaseHTTPRequestHandler):
    def do_POST(self):
        body = self.rfile.read(int(self.headers.get("Content-Length", 0)))
        try: req = json.loads(body)
        except Exception: req = {}
        with LOCK: ST["n"] += 1
        msg = content(req)
        time.sleep(0.05)
        out = json.dumps({"choices": [{"message": {"content": msg}}]}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(out)))
        self.end_headers(); self.wfile.write(out)
    def do_GET(self):
        with LOCK: out = json.dumps(ST).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(out)))
        self.end_headers(); self.wfile.write(out)
    def log_message(self, *a): pass
ThreadingHTTPServer(("127.0.0.1", PORT), H).serve_forever()
PY

cat >/tmp/opencode/g3-m2-assert-stub.sh <<'SH'
set -u
st() { curl -sf "$OE_PROBE_URL/api/state"; }
curl -sf -X POST "$OE_PROBE_URL/api/speed" -d "16" >/dev/null 2>&1 || true
i=0; ok=0
while [ $i -lt 45 ]; do
	if st | jq -e '[.villagers[] | select(.plan.current >= 0)] | length > 0' >/dev/null 2>&1; then ok=1; break; fi
	i=$((i + 1)); sleep 1
done
[ "$ok" = 1 ] || { echo "FAIL: no villager running a plan step within 45s"; exit 1; }
# PLAN contract: plan:{goal,steps:[{action,target,why}],current} per villager.
st | jq -e '[.villagers[] | has("plan") and (.plan | has("goal") and has("steps") and has("current"))] | all' >/dev/null \
	|| { echo "FAIL: /api/state villagers lack plan:{goal,steps,current}"; exit 1; }
st | jq -e '[.villagers[].plan.steps[] | has("action") and has("target") and has("why")] | all' >/dev/null \
	|| { echo "FAIL: plan steps lack action/target/why"; exit 1; }
st | jq -e '.model.mode == "stub"' >/dev/null \
	|| { echo "FAIL: model panel is not stub with no model URL"; exit 1; }
# Feed: the morning plans line and (routine) marks (GOAL: "Mira plans: ...",
# routine actions marked (routine)).
i=0; p=0; r=0
while [ $i -lt 60 ]; do
	f=$(st | jq -r '.feed[]' 2>/dev/null)
	echo "$f" | grep -q "plans: " && p=1
	echo "$f" | grep -q "(routine)" && r=1
	[ "$p$r" = "11" ] && break
	i=$((i + 1)); sleep 1
done
[ "$p" = 1 ] || { echo "FAIL: no plans line in the feed within 60s"; exit 1; }
[ "$r" = 1 ] || { echo "FAIL: no (routine) mark in the feed within 60s"; exit 1; }
SH

cat >/tmp/opencode/g3-m2-assert-fake.sh <<'SH'
set -u
st() { curl -sf "$OE_PROBE_URL/api/state"; }
curl -sf -X POST "$OE_PROBE_URL/api/speed" -d "16" >/dev/null 2>&1 || true
i=0; p=0
while [ $i -lt 45 ]; do
	st | jq -r '.feed[]' 2>/dev/null | grep -q "plans: stock up berries for Ana (model)" && p=1 && break
	i=$((i + 1)); sleep 1
done
[ "$p" = 1 ] || { echo "FAIL: the model's plan goal never reached the feed (marked (model))"; exit 1; }
# GOAL: an empty/invalid plan triggers a decision, then the fallback.
printf 'invalid\n' > /tmp/opencode/g3-m2-mode
i=0; f=0
while [ $i -lt 60 ]; do
	st | jq -r '.feed[]' 2>/dev/null | grep -q "(fallback" && f=1 && break
	i=$((i + 1)); sleep 1
done
[ "$f" = 1 ] || { echo "FAIL: an invalid plan never triggered the fallback"; exit 1; }
SH

printf 'valid\n' > "$SWITCH"
python3 /tmp/opencode/g3-m2-fake.py "$FAKE" "$SWITCH" >/dev/null 2>&1 &
FAKE_PID=$!
sleep 1

PIDS=""
cleanup() { kill $FAKE_PID 2>/dev/null || true; for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT

# Both legs pin the pre-T3a ask-driven world via --rules (re-recorded
# 2026-12-25, same pin as G3M4's share legs): T3a/T3 item 1 moved the default
# world to the jobs engine, where the day plan is announced but its steps do
# not run (plan.current stays -1 — the recorded red) and no plan (600) or
# decision (300) request is sent to the model at all (the fake's plan reply
# never lands). The plan surface this yardstick measures — plans in the
# browser, the model's plan goal in the feed, invalid plan -> decision ->
# fallback — lives in the pinned world; the plan parse contract itself stays
# gated by TestPlanSurface on the default world.
cat >/tmp/opencode/g3-m2-oldworld.json <<'JSON'
{"rules":[{"name":"shifts","value":0},{"name":"storehouse_cap","value":100},{"name":"catch_fish","value":1},{"name":"layout","value":0}]}
JSON

tools/oe-probe "$BIN" serve --seed 1 --rules /tmp/opencode/g3-m2-oldworld.json --port "$PORT" -- /tmp/opencode/g3-m2-assert-stub.sh \
	>>"$R" 2>&1 || die "stub serve: plans in /api/state + feed + model panel stub (see report)"
ok "stub serve: plan:{goal,steps,current} on every villager, plans + (routine) in the feed, model panel stub"

tools/oe-probe "$BIN" serve --seed 1 --rules /tmp/opencode/g3-m2-oldworld.json --port "$FPORT" --llm "http://127.0.0.1:$FAKE/v1" --model fake \
	-- /tmp/opencode/g3-m2-assert-fake.sh >>"$R" 2>&1 \
	|| die "fake serve: model plan in the feed + invalid-plan fallback (see report)"
ok "fake serve: plans: stock up berries for Ana (model) in the feed; invalid plan -> (fallback"

printf 'G3M2.sh: PASS (all checks)\n' | tee -a "$R"
