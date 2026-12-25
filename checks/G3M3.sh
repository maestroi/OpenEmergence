#!/bin/sh
# checks/G3M3.sh — goal-3 M3 yardstick: slots and request fields (GOAL
# outcomes 3+4, ACCEPTANCE M3). Unit gates: llm TestRequestFields, cmd
# TestSlotsLine + TestNoPropsSlots (literal names). Live: serve against a fake
# OpenAI server whose GET /props reports total_slots 8 and answers in 0.5 s
# prints "model server: 8 slots"; at 4x the fake never sees more than 8
# requests at once and most decisions/plans come from the model; every request
# carries max_tokens (300 decision / 600 plan) and chat_template_kwargs
# enable_thinking false; against a fake without /props the game uses 2 and
# prints "model server: slot count unknown, using 2". Never a real model. Red
# until M3 closes. Headless, no human action; artifacts under /tmp/opencode;
# report to $(git rev-parse --git-dir)/openloop-evidence/G3M3.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G3M3.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g3-m3
PORT=8983; NPORT=8984; FAKE=8963; NFAKE=8964
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

go test ./internal/llm -run TestRequestFields -v -count=1 \
	>/tmp/opencode/g3-m3-llm.log 2>&1
grep -q -- "--- PASS: TestRequestFields" /tmp/opencode/g3-m3-llm.log \
	|| { sed -n '1,8p' /tmp/opencode/g3-m3-llm.log >> "$R"; \
	     die "go test llm: TestRequestFields missing or not passing"; }
go test ./cmd/openemergence -run 'TestSlotsLine|TestNoPropsSlots' -v -count=1 \
	>/tmp/opencode/g3-m3-cmd.log 2>&1
for t in TestSlotsLine TestNoPropsSlots; do
	grep -q -- "--- PASS: $t" /tmp/opencode/g3-m3-cmd.log \
		|| { sed -n '1,8p' /tmp/opencode/g3-m3-cmd.log >> "$R"; \
		     die "go test cmd: $t missing or not passing"; }
done
ok "unit gates: llm TestRequestFields; cmd TestSlotsLine TestNoPropsSlots"

for port in "$PORT" "$NPORT" "$FAKE" "$NFAKE"; do
	if curl -sf --max-time 1 "http://localhost:$port/" >/dev/null 2>&1; then
		die "port $port already in use (stale server?)"
	fi
done

# One fake generator: PROPS=1 serves GET /props {"total_slots": 8}; DELAY is
# the fixed reply delay (LESSONS: never block on the request context).
cat >/tmp/opencode/g3-m3-fake.py <<'PY'
import json, sys, threading, time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
PROPS, DELAY, PORT = sys.argv[1] == "props", float(sys.argv[2]), int(sys.argv[3])
LOCK = threading.Lock(); ST = {"n": 0, "cur": 0, "max": 0, "toks": [], "think": []}
class H(BaseHTTPRequestHandler):
    def do_POST(self):
        body = self.rfile.read(int(self.headers.get("Content-Length", 0)))
        try:
            req = json.loads(body)
            toks = req.get("max_tokens")
            think = (req.get("chat_template_kwargs") or {}).get("enable_thinking")
        except Exception:
            toks, think = None, None
        with LOCK:
            ST["n"] += 1; ST["cur"] += 1; ST["max"] = max(ST["max"], ST["cur"])
            ST["toks"].append(toks); ST["think"].append(think)
        time.sleep(DELAY)
        with LOCK: ST["cur"] -= 1
        msg = json.dumps({"action": "idle", "target": "", "say": "", "reason": "model said so"})
        out = json.dumps({"choices": [{"message": {"content": msg}}]}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(out)))
        self.end_headers(); self.wfile.write(out)
    def do_GET(self):
        if self.path == "/props":
            if not PROPS:
                self.send_response(404); self.end_headers(); return
            out = json.dumps({"total_slots": 8}).encode()
        else:
            with LOCK: out = json.dumps(ST).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(out)))
        self.end_headers(); self.wfile.write(out)
    def log_message(self, *a): pass
ThreadingHTTPServer(("127.0.0.1", PORT), H).serve_forever()
PY

cat >/tmp/opencode/g3-m3-assert.sh <<'SH'
set -u
grep -q "model server: 8 slots" "$OE_PROBE_LOG" \
	|| { echo "FAIL: startup line 'model server: 8 slots' missing"; exit 1; }
curl -sf -X POST "$OE_PROBE_URL/api/speed" -d "4" >/dev/null 2>&1 || true
i=0; m=0
while [ $i -lt 60 ]; do
	n=$(curl -sf "$OE_PROBE_URL/api/state" | jq -r '.feed[]' 2>/dev/null | grep -c "(model)" || true)
	[ "${n:-0}" -ge 3 ] && m=1 && break
	i=$((i + 1)); sleep 1
done
[ "$m" = 1 ] || { echo "FAIL: fewer than 3 (model)-marked decisions at 4x within 60s"; exit 1; }
stats=$(curl -sf "http://localhost:8963/" 2>/dev/null) || { echo "FAIL: fake not answering stats"; exit 1; }
printf '%s' "$stats" | python3 -c "
import json,sys
s = json.load(sys.stdin)
assert s['n'] >= 1, 'no requests reached the model'
assert s['max'] <= 8, 'more than 8 requests open at once: %r' % s['max']
assert all(t in (300, 600) for t in s['toks']), 'max_tokens wrong: %r' % (s['toks'][:5],)
assert all(t is False for t in s['think']), 'enable_thinking not false: %r' % (s['think'][:5],)
print('fake: %d requests, max %d open, max_tokens 300/600, thinking off' % (s['n'], s['max']))
" || { echo "FAIL: slot cap / max_tokens / thinking (see report)"; exit 1; }
SH

cat >/tmp/opencode/g3-m3-assert-noprops.sh <<'SH'
set -u
grep -q "model server: slot count unknown, using 2" "$OE_PROBE_LOG" \
	|| { echo "FAIL: 'model server: slot count unknown, using 2' missing"; exit 1; }
SH

python3 /tmp/opencode/g3-m3-fake.py props 0.5 "$FAKE" >/dev/null 2>&1 &
F1=$!
python3 /tmp/opencode/g3-m3-fake.py noprops 0.5 "$NFAKE" >/dev/null 2>&1 &
F2=$!
sleep 1
PIDS="$F1 $F2"
cleanup() { for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT

# The 8-slot leg pins the pre-T3a ask-driven world via --rules (re-recorded
# 2026-12-25, same pin as G3M4's share legs): T3a/T3 item 1 moved the default
# world to the jobs engine, whose choice replies are {"do","why"} at
# max_tokens 80 — the fake's decision reply is out of the options (dropped),
# no plan (600) or decision (300) request is sent and no (model) mark appears
# (the recorded red). The slot probe, the cap and the request fields are the
# ask-driven contract this leg measures. The no-/props leg stays on the
# default world (its startup line is world-independent).
cat >/tmp/opencode/g3-m3-oldworld.json <<'JSON'
{"rules":[{"name":"shifts","value":0},{"name":"storehouse_cap","value":100},{"name":"catch_fish","value":1},{"name":"layout","value":0}]}
JSON

tools/oe-probe "$BIN" serve --seed 1 --rules /tmp/opencode/g3-m3-oldworld.json --port "$PORT" --llm "http://127.0.0.1:$FAKE/v1" --model fake \
	-- /tmp/opencode/g3-m3-assert.sh >>"$R" 2>&1 \
	|| die "slots serve: 8-slot line, cap, max_tokens, thinking (see report)"
ok "8-slot fake: 'model server: 8 slots', <=8 open, max_tokens 300/600, enable_thinking false, (model) marks at 4x"

# A fake without /props: the game uses 2 and says so (GOAL outcome 3).
tools/oe-probe "$BIN" serve --seed 1 --port "$NPORT" --llm "http://127.0.0.1:$NFAKE/v1" --model fake \
	-- /tmp/opencode/g3-m3-assert-noprops.sh >>"$R" 2>&1 \
	|| die "no-props serve: 'model server: slot count unknown, using 2' (see report)"
ok "no-/props fake: 'model server: slot count unknown, using 2'"

printf 'G3M3.sh: PASS (all checks)\n' | tee -a "$R"
