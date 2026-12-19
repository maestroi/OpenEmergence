#!/bin/sh
# checks/M7.sh — milestone M7 yardstick: the model client works and breaks
# safe. Fake OpenAI-compatible HTTP server only — never a real model (GOAL L19).
# 2026-12-19 ruling (PLAN.md M7): the old `grep -q '^survivors: 10$'`
# assertions are unpassable under GOAL's needs math (an idle model dies at
# ~170, the L29 fallback at ~260, 0 survivors at 400 — wiki/Model client and
# fallback); rewritten to the item's promise: run exits 0, the world keeps
# ticking to the end, the feed carries the model's reason (live) / the
# fallback (dead server), and a save from the model run replays without the
# model (GOAL outcome 4).
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/M7.txt"
: > "$R"
PIDS=""
cleanup() { for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-m7-checks
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
go test ./internal/llm -count=1 >/tmp/opencode/oe-m7-test.log 2>&1 \
	|| { cat /tmp/opencode/oe-m7-test.log; die "go test ./internal/llm failed (fake-server tests)"; }
ok "go test ./internal/llm: client tested against an httptest fake server"

cat >/tmp/opencode/oe-m7-fake.py <<'PY'
import json
from http.server import BaseHTTPRequestHandler, HTTPServer

class H(BaseHTTPRequestHandler):
    def do_POST(self):
        self.rfile.read(int(self.headers.get('Content-Length', 0)))
        msg = json.dumps({"action": "idle", "target": "", "say": "hello",
                          "reason": "model said so"})
        body = json.dumps({"choices": [{"message": {"content": msg}}]}).encode()
        self.send_response(200)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *a):
        pass

HTTPServer(('127.0.0.1', 8946), H).serve_forever()
PY
python3 /tmp/opencode/oe-m7-fake.py >/dev/null 2>&1 &
PIDS="$PIDS $!"
sleep 1
"$BIN" run --seed 1 --ticks 400 --llm http://127.0.0.1:8946/v1 --model fake-model \
	--save /tmp/opencode/oe-m7-save.json >/tmp/opencode/oe-m7-live.log 2>&1 \
	|| die "run against the fake model exited non-zero"
grep -q '^state: ' /tmp/opencode/oe-m7-live.log || die "world did not keep ticking to the end"
grep -q 'model said so' /tmp/opencode/oe-m7-live.log \
	|| die "the model's stated reason is missing from the feed"
ok "live model: run exits 0, world ticks to the end, feed carries the model's reason"

# A save from the model run replays without calling the model (GOAL outcome 4).
"$BIN" replay /tmp/opencode/oe-m7-save.json >/tmp/opencode/oe-m7-replay.log 2>&1 \
	|| die "replay of the model run exited non-zero"
grep -q '^replay ok$' /tmp/opencode/oe-m7-replay.log || die "replay did not report 'replay ok'"
ok "model-run save replays: 'replay ok', the model is never called"

kill $(echo $PIDS | awk '{print $NF}') 2>/dev/null; sleep 1

# Dead server -> fallback in the feed, world never stops.
if curl -sf --max-time 1 http://127.0.0.1:8947/ >/dev/null 2>&1; then
	die "port 8947 unexpectedly in use"
fi
"$BIN" run --seed 1 --ticks 400 --llm http://127.0.0.1:8947/v1 --model fake-model \
	>/tmp/opencode/oe-m7-dead.log 2>&1 || die "run against a dead model exited non-zero"
grep -q '^state: ' /tmp/opencode/oe-m7-dead.log || die "world did not keep ticking with a dead model"
grep -qi 'fallback' /tmp/opencode/oe-m7-dead.log || die "feed does not report the fallback"
ok "dead server: run exits 0, world keeps ticking, fallback in the feed"

printf 'M7.sh: PASS (all checks)\n' | tee -a "$R"
