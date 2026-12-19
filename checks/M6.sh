#!/bin/sh
# checks/M6.sh — goal-2 M6 yardstick: exact replay preserved.
# GOAL outcome 6 + ACCEPTANCE M6: a save from `serve` (here against a fake
# model) replays with `openemergence replay FILE` to the same state hash
# without calling a model (the fake's request count must not grow during
# replay); saves, metrics and the hash cover memories and relationship scores
# (PLAN save contract: memories, relations, decisions[].source, hashes);
# `serve --load FILE` continues that world; a tampered save reports the first
# differing tick and exits 1. Goal 1's saves need not load. Red until M6
# closes. Headless, no human action; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/M6.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/M6.txt"
: > "$R"
PIDS=""
cleanup() { for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-m6-g2
PORT=8974   # serve under test
LOAD_PORT=8979
FAKE=8978   # fake model server (fast; counts requests)

go build -o "$BIN" ./cmd/openemergence || die "go build failed"

cat >/tmp/opencode/oe-m6-g2-fake.py <<'PY'
import json, sys, threading
from http.server import BaseHTTPRequestHandler, HTTPServer
LOCK = threading.Lock()
N = [0]

class H(BaseHTTPRequestHandler):
    def do_POST(self):
        self.rfile.read(int(self.headers.get("Content-Length", 0)))
        with LOCK:
            N[0] += 1
        msg = json.dumps({"action": "idle", "target": "", "say": "",
                          "reason": "model said so"})
        out = json.dumps({"choices": [{"message": {"content": msg}}]}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(out)))
        self.end_headers()
        self.wfile.write(out)

    def do_GET(self):
        with LOCK:
            out = str(N[0]).encode()
        self.send_response(200)
        self.send_header("Content-Length", str(len(out)))
        self.end_headers()
        self.wfile.write(out)

    def log_message(self, *a):
        pass

HTTPServer(("127.0.0.1", int(sys.argv[1])), H).serve_forever()
PY

for port in "$PORT" "$LOAD_PORT" "$FAKE"; do
	if curl -sf --max-time 1 "http://localhost:$port/" >/dev/null 2>&1; then
		die "port $port already in use (stale server?)"
	fi
done
python3 /tmp/opencode/oe-m6-g2-fake.py "$FAKE" >/dev/null 2>&1 &
PIDS="$PIDS $!"
sleep 1

"$BIN" serve --seed 1 --port "$PORT" --llm "http://127.0.0.1:$FAKE/v1" \
	--model fake >/tmp/opencode/oe-m6-g2-serve.log 2>&1 &
PIDS="$PIDS $!"
sleep 1
# 16x for ~96 ticks: spawn is 00:00 night, so decisions only start after
# 06:00 (tick 24) — the save must carry real decisions to tamper and replay.
curl -sf -X POST "http://localhost:$PORT/api/speed" -d "16" >/dev/null 2>&1 \
	|| die "POST /api/speed 16 failed"
sleep 3
saved=$(curl -sf -X POST "http://localhost:$PORT/api/save" \
	| python3 -c "import json,sys; print(json.load(sys.stdin)['path'])") \
	|| die "POST /api/save gave no path"
[ -s "$saved" ] || die "save file missing/empty: $saved"
tick_saved=$(python3 -c "import json; print(json.load(open('$saved'))['tick'])") \
	|| die "save has no tick"

# The save covers memories, relationship scores and decision sources, and
# carries per-tick hashes (PLAN save contract, M4/M6).
python3 - <<PY >>"$R" 2>&1 || die "save does not cover memories/relations/source/hashes"
import json
d = json.load(open("$saved"))
for k in ("memories", "relations", "hashes"):
    assert k in d, "save lacks %s (PLAN save contract)" % k
assert d["decisions"] and all("source" in x for x in d["decisions"]), \
    "decisions lack source"
assert d["hashes"], "no per-tick hashes"
print("save: memories, relations, decisions[].source, %d hashes" % len(d["hashes"]))
PY
ok "save covers memories, relations, decision sources, per-tick hashes"

# Replay of the serve save: same state, and the model is never called.
# The window must measure replay alone: serve's own required background
# traffic (GOAL outcome 5) grows the fake's counter through it, so pause
# serve first (its clock freezes) and let in-flight asks land — the request
# count in the window is then attributable to the replay process alone
# (PLAN M6 ruling: repair the window in place keeping its intent; the
# assertion still dies if replay calls the model).
curl -sf -X POST "http://localhost:$PORT/api/pause" >/dev/null 2>&1 \
	|| die "POST /api/pause failed"
sleep 1
n0=$(curl -sf "http://localhost:$FAKE/")
"$BIN" replay "$saved" >/tmp/opencode/oe-m6-g2-replay.log 2>&1 \
	|| die "replay of the serve save exited non-zero"
grep -q 'replay ok' /tmp/opencode/oe-m6-g2-replay.log || die "no 'replay ok'"
last_hash=$(python3 -c "import json; d=json.load(open('$saved')); print('%016x' % d['hashes'][-1])")
grep -q "state: $last_hash" /tmp/opencode/oe-m6-g2-replay.log \
	|| die "replay hash differs from the save's last tick hash"
n1=$(curl -sf "http://localhost:$FAKE/")
[ "$n0" = "$n1" ] || die "replay called the model (requests $n0 -> $n1)"
ok "replay: 'replay ok', hash matches the save, no model call during replay"

# serve --load continues the saved world.
kill $(echo $PIDS | awk '{print $NF}') 2>/dev/null
sleep 1
"$BIN" serve --load "$saved" --port "$LOAD_PORT" \
	>/tmp/opencode/oe-m6-g2-load.log 2>&1 &
PIDS="$PIDS $!"
sleep 2
curl -sf "http://localhost:$LOAD_PORT/api/state" \
	| python3 -c "import json,sys; d=json.load(sys.stdin); assert d['seed']==1 and d['tick']>=$tick_saved, d" \
	|| die "serve --load did not continue the saved world"
ok "serve --load continues the saved world (tick >= $tick_saved)"
kill $(echo $PIDS | awk '{print $NF}') 2>/dev/null

# Tampered save: first differing tick, exit 1 (the check can fail).
cp "$saved" /tmp/opencode/oe-m6-g2-save-tamper.json
python3 - <<'PY' || die "could not tamper the save"
import json
p = '/tmp/opencode/oe-m6-g2-save-tamper.json'
d = json.load(open(p))
d['decisions'][0]['tick'] += 1
json.dump(d, open(p, 'w'))
PY
if "$BIN" replay /tmp/opencode/oe-m6-g2-save-tamper.json \
	>/tmp/opencode/oe-m6-g2-tamper.log 2>&1; then
	die "tampered save replayed clean"
fi
grep -qE '^tick [0-9]+ differs$' /tmp/opencode/oe-m6-g2-tamper.log \
	|| die "no 'tick N differs' line for the tampered save"
ok "tampered save: 'tick N differs', exit 1"

printf 'M6.sh: PASS (all checks)\n' | tee -a "$R"
