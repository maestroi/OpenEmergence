#!/bin/sh
# checks/M5.sh — goal-2 M5 yardstick: a slow model never stalls the world.
# GOAL outcome 5 + ACCEPTANCE M5: against a fake OpenAI-compatible server
# answering every request after 3 s (never a real model): the clock still
# advances ~2 ticks/s at 1x; never more than --llm-parallel (default 2)
# requests are open at once; requests send response_format json_object; the
# feed marks each decision's source ((model)/(stub)/(fallback: ...)) and
# decisions come from the model; a prose reply counts as failed and triggers
# the fallback. Unit gates: the slow-server/concurrency/timeout/json-object/
# reasoning/prose tests (M5a/M5b pins) — including the 600-tick decision
# counts. Red until M5 closes. Headless, no human action; artifacts under
# /tmp/opencode; report to $(git rev-parse --git-dir)/openloop-evidence/M5.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/M5.txt"
: > "$R"
PIDS=""
cleanup() { for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-m5-g2
PORT=8975        # serve against the 3 s fake model
PROSE_PORT=8974  # serve against the prose fake
FAKE=8976        # 3 s fake OpenAI server
PROSE=8977       # prose (non-JSON) fake

go build -o "$BIN" ./cmd/openemergence || die "go build failed"

# Unit gates: slow-server, concurrency, timeout, json_object, reasoning,
# prose->fallback (llm) and pacing/thinking/source-mark (cmd).
go test ./internal/llm -run 'Parallel|Timeout|SlowServer|JsonObject|Reasoning|Prose|Fallback' \
	-v -count=1 >/tmp/opencode/oe-m5-g2-llm.log 2>&1
for t in TestParallel TestTimeout TestSlowServer TestJsonObject \
	TestReasoning TestProse TestFallback; do
	grep -q -- "--- PASS: $t" /tmp/opencode/oe-m5-g2-llm.log \
		|| { sed -n '1,5p' /tmp/opencode/oe-m5-g2-llm.log >> "$R"; \
		     die "go test llm: $t missing or not passing"; }
done
go test ./cmd/openemergence -run 'Paced|Parallel|Thinking|SourceMark' \
	-v -count=1 >/tmp/opencode/oe-m5-g2-cmd.log 2>&1
for t in TestPaced TestParallel TestThinking TestSourceMark; do
	grep -q -- "--- PASS: $t" /tmp/opencode/oe-m5-g2-cmd.log \
		|| { sed -n '1,5p' /tmp/opencode/oe-m5-g2-cmd.log >> "$R"; \
		     die "go test cmd: $t missing or not passing"; }
done
ok "unit gates: llm Parallel/Timeout/SlowServer/JsonObject/Reasoning/Prose/Fallback; cmd Paced/Parallel/Thinking/SourceMark"

for port in "$PORT" "$PROSE_PORT" "$FAKE" "$PROSE"; do
	if curl -sf --max-time 1 "http://localhost:$port/" >/dev/null 2>&1; then
		die "port $port already in use (stale server?)"
	fi
done
cat >/tmp/opencode/oe-m5-g2-fake.py <<'PY'
import json, os, sys, threading, time
from http.server import BaseHTTPRequestHandler, HTTPServer
MODE = sys.argv[1]          # "slow" | "prose"
LOCK = threading.Lock()
STATE = {"cur": 0, "max": 0, "n": 0, "fmts": []}

class H(BaseHTTPRequestHandler):
    def do_POST(self):
        body = self.rfile.read(int(self.headers.get("Content-Length", 0)))
        with LOCK:
            STATE["n"] += 1
            STATE["cur"] += 1
            STATE["max"] = max(STATE["max"], STATE["cur"])
            try:
                STATE["fmts"].append(json.loads(body).get("response_format"))
            except Exception:
                STATE["fmts"].append(None)
        time.sleep(3)  # fixed 3 s reply (LESSONS: never block on request context)
        with LOCK:
            STATE["cur"] -= 1
        if MODE == "slow":
            msg = json.dumps({"action": "idle", "target": "", "say": "",
                              "reason": "model said so"})
        else:
            msg = "sure thing, I am idle"  # prose, not JSON -> fallback
        out = json.dumps({"choices": [{"message": {"content": msg}}]}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(out)))
        self.end_headers()
        self.wfile.write(out)

    def do_GET(self):
        with LOCK:
            out = json.dumps(STATE).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(out)))
        self.end_headers()
        self.wfile.write(out)

    def log_message(self, *a):
        pass

HTTPServer(("127.0.0.1", int(sys.argv[2])), H).serve_forever()
PY

python3 /tmp/opencode/oe-m5-g2-fake.py slow "$FAKE" >/dev/null 2>&1 &
PIDS="$PIDS $!"
python3 /tmp/opencode/oe-m5-g2-fake.py prose "$PROSE" >/dev/null 2>&1 &
PIDS="$PIDS $!"
sleep 1

tick() { curl -sf "http://localhost:$1/api/state" \
	| python3 -c "import json,sys; print(json.load(sys.stdin)['tick'])"; }
wait_feed() { # $1=port $2=mark $3=seconds cap — poll until the feed carries $2
	i=0
	while [ $i -lt "$3" ]; do
		n=$(curl -sf "http://localhost:$1/api/state" \
			| python3 -c "import json,sys,re; f=json.load(sys.stdin)['feed']; print(sum(1 for e in f if re.search(r'\($2', e)))" 2>/dev/null) || n=0
		[ "${n:-0}" -ge 1 ] && return 0
		i=$((i + 1)); sleep 1
	done
	return 1
}

"$BIN" serve --seed 1 --port "$PORT" --llm "http://127.0.0.1:$FAKE/v1" \
	--model fake >/tmp/opencode/oe-m5-g2.log 2>&1 &
PIDS="$PIDS $!"
"$BIN" serve --seed 1 --port "$PROSE_PORT" --llm "http://127.0.0.1:$PROSE/v1" \
	--model fake >/tmp/opencode/oe-m5-g2-prose.log 2>&1 &
PIDS="$PIDS $!"
sleep 2

t1=$(tick "$PORT"); sleep 5; t2=$(tick "$PORT")
d=$((t2 - t1))
[ "$d" -ge 6 ] || die "clock stalled against the 3 s model ($d ticks in 5 s at 1x)"
ok "clock keeps running against the 3 s model ($d ticks in 5 s at 1x, ~2 ticks/s)"

# 16x so a first ask->reply cycle happens inside the check's time budget
# (spawn is 00:00 night; the first decision lands after 06:00 = tick 24).
curl -sf -X POST "http://localhost:$PORT/api/speed" -d "16" >/dev/null 2>&1 \
	|| die "POST /api/speed 16 failed"
curl -sf -X POST "http://localhost:$PROSE_PORT/api/speed" -d "16" >/dev/null 2>&1 || true
wait_feed "$PORT" "model" 25 || die "no model-marked decision within 25 s at 16x"
ok "decisions arrive from the model and are marked (model)"

stats=$(curl -sf "http://localhost:$FAKE/" 2>/dev/null) \
	|| die "fake model server not answering stats"
printf '%s' "$stats" | python3 -c "
import json,sys
s = json.load(sys.stdin)
assert s['max'] <= 2, 'more than 2 requests open at once: %r' % s['max']
assert s['n'] >= 1, 'no requests reached the model'
# The T3 merge's choice asks carry a JSON schema inside response_format
# (internal/llm/choose_options_test.go pins it); the requirement is the type.
assert all(isinstance(f, dict) and f.get('type') == 'json_object' for f in s['fmts']), 'response_format wrong: %r' % (s['fmts'][:3],)
print('fake model: %d requests, max %d open, response_format json_object' % (s['n'], s['max']))
" >>"$R" 2>&1 || die "concurrency/response_format: see report"
ok "concurrency <= 2 and response_format json_object on every request"

wait_feed "$PROSE_PORT" "fallback" 25 \
	|| die "a prose reply did not trigger the fallback mark"
ok "prose reply counts as failed: (fallback in the feed)"

for p in $PIDS; do kill "$p" 2>/dev/null || true; done
printf 'M5.sh: PASS (all checks)\n' | tee -a "$R"
