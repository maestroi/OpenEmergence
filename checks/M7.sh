#!/bin/sh
# checks/M7.sh — milestone M7 yardstick: the model client works and breaks
# safe. Fake OpenAI-compatible HTTP server only — never a real model (GOAL L19).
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
	|| die "go test ./internal/llm failed (fake-server tests)"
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
	>/tmp/opencode/oe-m7-live.log 2>&1 || die "run against the fake model exited non-zero"
grep -q '^survivors: 10$' /tmp/opencode/oe-m7-live.log || die "world stopped with a live model"
grep -q 'model said so' /tmp/opencode/oe-m7-live.log \
	|| die "the model's stated reason is missing from the feed"
ok "live model: replies applied, feed carries the model's reason, world keeps running"

kill $(echo $PIDS | awk '{print $NF}') 2>/dev/null; sleep 1

# Dead server -> fallback in the feed, world never stops.
if curl -sf --max-time 1 http://127.0.0.1:8947/ >/dev/null 2>&1; then
	die "port 8947 unexpectedly in use"
fi
"$BIN" run --seed 1 --ticks 400 --llm http://127.0.0.1:8947/v1 --model fake-model \
	>/tmp/opencode/oe-m7-dead.log 2>&1 || die "run against a dead model exited non-zero"
grep -q '^survivors: 10$' /tmp/opencode/oe-m7-dead.log || die "world stopped with a dead model"
grep -qi 'fallback' /tmp/opencode/oe-m7-dead.log || die "feed does not report the fallback"
ok "dead server: fallback in the feed, world never stops"

printf 'M7.sh: PASS (all checks)\n' | tee -a "$R"
