#!/bin/sh
# checks/G3M5.sh — goal-3 M5 yardstick: a careless model can't starve the
# village (GOAL outcome 6, ACCEPTANCE M5). A fake that never answers eat
# (always gather/move_to): after 3 game days at 16x all 10 villagers are alive
# because routine eating does not depend on the model; /api/state carries the
# deaths[] list (empty while nobody died — the panel's death list surface).
# Any deaths in a correct product would show in the feed as "Name: died:
# starved" and stay listed. Never a real model. Red until M5 closes. Headless,
# no human action; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G3M5.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G3M5.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g3-m5
PORT=8987; FAKE=8967
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

for port in "$PORT" "$FAKE"; do
	if curl -sf --max-time 1 "http://localhost:$port/" >/dev/null 2>&1; then
		die "port $port already in use (stale server?)"
	fi
done

cat >/tmp/opencode/g3-m5-fake.py <<'PY'
import json, sys, threading, time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
PORT = int(sys.argv[1])
LOCK = threading.Lock(); ST = {"n": 0}
class H(BaseHTTPRequestHandler):
    def do_POST(self):
        self.rfile.read(int(self.headers.get("Content-Length", 0)))
        with LOCK:
            ST["n"] += 1; n = ST["n"]
        time.sleep(0.05)
        # The careless model: never eat, always gather or move_to (GOAL
        # outcome 6's reference fake).
        act = "gather" if n % 2 else "move_to"
        msg = json.dumps({"action": act, "target": "", "say": "", "reason": "careless model"})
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

cat >/tmp/opencode/g3-m5-assert.sh <<'SH'
set -u
st() { curl -sf "$OE_PROBE_URL/api/state"; }
curl -sf -X POST "$OE_PROBE_URL/api/speed" -d "16" >/dev/null 2>&1 || true
i=0; t=0
while [ $i -lt 120 ]; do
	t=$(st | jq -r '.tick' 2>/dev/null) || t=0
	[ "${t:-0}" -ge 440 ] && break   # 3 game days = 3*144 ticks, + margin
	i=$((i + 1)); sleep 1
done
[ "${t:-0}" -ge 440 ] || { echo "FAIL: world did not reach 3 game days"; exit 1; }
# GOAL outcome 6: all 10 villagers alive after 3 game days.
st | jq -e '.villagers | length == 10' >/dev/null \
	|| { echo "FAIL: not 10 villagers listed after 3 game days"; exit 1; }
st | jq -e '[.villagers[] | select(.health <= 0)] | length == 0' >/dev/null \
	|| { echo "FAIL: villagers starved against the careless model (routine eating must not depend on the model)"; exit 1; }
# The death-list surface: deaths[] exists (empty while nobody died; a
# correct product lists "Name: died: starved" there and in the feed).
st | jq -e 'has("deaths") and (.deaths | type == "array")' >/dev/null \
	|| { echo "FAIL: /api/state lacks the deaths[] list"; exit 1; }
st | jq -e '.deaths | length == 0' >/dev/null \
	|| { echo "FAIL: deaths listed while every villager is alive: $(st | jq -c '.deaths')"; exit 1; }
SH

python3 /tmp/opencode/g3-m5-fake.py "$FAKE" >/dev/null 2>&1 & F1=$!
sleep 1
PIDS="$F1"
cleanup() { for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT

tools/oe-probe "$BIN" serve --seed 1 --villagers 10 --port "$PORT" --llm "http://127.0.0.1:$FAKE/v1" --model fake \
	-- /tmp/opencode/g3-m5-assert.sh >>"$R" 2>&1 \
	|| die "careless model: villagers starved or deaths[] missing (see report)"
ok "3 game days against the never-eat fake: 10/10 alive, deaths[] listed"

printf 'G3M5.sh: PASS (all checks)\n' | tee -a "$R"
