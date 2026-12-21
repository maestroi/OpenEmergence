#!/bin/sh
# checks/G3M7.sh — goal-3 M7 yardstick: autosave and resume (GOAL outcome 8,
# ACCEPTANCE M7). Unit gate: cmd TestAutosaveResume (literal name). Live:
# serve --autosave DIR through 3 game days at 16x writes a whole-world save at
# 06:00 each day (map, bushes, field, villagers, clock, RNG + decisions since
# the previous autosave), newest-7 and under 1 MB; serve --resume DIR continues
# from the newest one — same day, villagers, needs, memories and relationships,
# never replaying history (the tick continues, the world does not restart);
# goal 2's exact replay holds from the autosave: `replay FILE` prints
# `replay ok` (a replay never calls a model). Never a real model. Red until M7
# closes. Headless, no human action; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G3M7.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G3M7.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g3-m7
PORT=8990; RPORT=8991; FAKE=8969
AUTO=/tmp/opencode/g3-m7-auto
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

go test ./cmd/openemergence -run TestAutosaveResume -v -count=1 \
	>/tmp/opencode/g3-m7-cmd.log 2>&1
grep -q -- "--- PASS: TestAutosaveResume" /tmp/opencode/g3-m7-cmd.log \
	|| { sed -n '1,8p' /tmp/opencode/g3-m7-cmd.log >> "$R"; \
	     die "go test cmd: TestAutosaveResume missing or not passing"; }
ok "unit gate: cmd TestAutosaveResume"

for port in "$PORT" "$RPORT" "$FAKE"; do
	if curl -sf --max-time 1 "http://localhost:$port/" >/dev/null 2>&1; then
		die "port $port already in use (stale server?)"
	fi
done

cat >/tmp/opencode/g3-m7-fake.py <<'PY'
import json, sys, threading, time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
PORT = int(sys.argv[1])
LOCK = threading.Lock(); ST = {"n": 0}
class H(BaseHTTPRequestHandler):
    def do_POST(self):
        self.rfile.read(int(self.headers.get("Content-Length", 0)))
        with LOCK: ST["n"] += 1
        time.sleep(0.05)
        msg = json.dumps({"action": "idle", "target": "", "say": "", "reason": "model said so"})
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

python3 /tmp/opencode/g3-m7-fake.py "$FAKE" >/dev/null 2>&1 & F1=$!
rm -rf "$AUTO"
"$BIN" serve --seed 1 --villagers 10 --port "$PORT" --llm "http://127.0.0.1:$FAKE/v1" --model fake --autosave "$AUTO" \
	>/tmp/opencode/g3-m7-serve.log 2>&1 &
SERVE=$!
PIDS="$F1 $SERVE"
cleanup() { for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT

up=0; i=0
while [ $i -lt 15 ]; do
	if curl -sf --max-time 1 "http://localhost:$PORT/api/state" >/dev/null 2>&1; then up=1; break; fi
	kill -0 "$SERVE" 2>/dev/null || { sed -n '1,5p' /tmp/opencode/g3-m7-serve.log >> "$R"; \
		die "serve --autosave exited before opening the port (flag missing?)"; }
	i=$((i + 1)); sleep 1
done
[ "$up" = 1 ] || die "serve --autosave never opened port $PORT"
curl -sf -X POST "http://localhost:$PORT/api/speed" -d "16" >/dev/null 2>&1 || true

# Three game days at 16x: autosaves at 06:00 each day (ticks 36, 180, 324).
i=0; nfiles=0
while [ $i -lt 90 ]; do
	nfiles=$(find "$AUTO" -maxdepth 1 -type f 2>/dev/null | wc -l)
	[ "$nfiles" -ge 3 ] && break
	kill -0 "$SERVE" 2>/dev/null || { sed -n '1,5p' /tmp/opencode/g3-m7-serve.log >> "$R"; \
		die "serve died before 3 autosaves"; }
	i=$((i + 1)); sleep 1
done
[ "$nfiles" -ge 3 ] || die "only $nfiles autosaves after 3 game days (want >= 3)"
ok "3 game days at 16x: $nfiles autosave files in DIR"

# The save document contract (GOAL: whole world + decisions since the
# previous autosave), newest-7 and under 1 MB for 10 villagers.
latest=$(ls -t "$AUTO"/* | head -1)
[ "$nfiles" -le 7 ] || die "more than 7 autosaves kept ($nfiles)"
for f in "$AUTO"/*; do
	sz=$(stat -c %s "$f")
	[ "$sz" -lt 1048576 ] || die "autosave $f is $sz bytes (>= 1 MB)"
done
jq -e 'has("tiles") and has("bushes") and has("field") and has("villagers") and has("tick") and has("rng") and has("decisions") and has("memories") and has("relations")' \
	"$latest" >/dev/null \
	|| { echo "FAIL: autosave lacks the whole-world keys (tiles/bushes/field/villagers/tick/rng/decisions/memories/relations)" >> "$R"; \
	     die "autosave document contract"; }
pre=$(curl -sf "http://localhost:$PORT/api/state")
pretick=$(printf '%s' "$pre" | jq -r '.tick'); preday=$(printf '%s' "$pre" | jq -r '.day')
autotick=$(jq -r '.tick' "$latest")
kill "$SERVE" 2>/dev/null || true
i=0
while [ $i -lt 10 ]; do
	curl -sf --max-time 1 "http://localhost:$PORT/api/state" >/dev/null 2>&1 || break
	i=$((i + 1)); sleep 1
done
ok "autosave doc: whole-world keys, newest-7, all < 1 MB (stopped at tick $pretick, latest autosave tick $autotick)"

# serve --resume DIR continues from the newest one — same day, villagers,
# needs, memories and relationships, never replaying history.
"$BIN" serve --port "$RPORT" --resume "$AUTO" >/tmp/opencode/g3-m7-resume.log 2>&1 &
RES=$!
PIDS="$PIDS $RES"
up=0; i=0
while [ $i -lt 15 ]; do
	if curl -sf --max-time 1 "http://localhost:$RPORT/api/state" >/dev/null 2>&1; then up=1; break; fi
	kill -0 "$RES" 2>/dev/null || { sed -n '1,5p' /tmp/opencode/g3-m7-resume.log >> "$R"; \
		die "serve --resume exited before opening the port"; }
	i=$((i + 1)); sleep 1
done
[ "$up" = 1 ] || die "serve --resume never opened port $RPORT"
post=$(curl -sf "http://localhost:$RPORT/api/state")
posttick=$(printf '%s' "$post" | jq -r '.tick'); postday=$(printf '%s' "$post" | jq -r '.day')
[ "$posttick" -ge "$autotick" ] || die "resume restarted history (tick $posttick < autosave tick $autotick)"
[ "$postday" -ge "$preday" ] || die "resume lost days ($preday -> $postday)"
printf '%s' "$post" | jq -e '.villagers | length == 10' >/dev/null || die "resume lost villagers"
# "Needs kept" pins the dead set against the autosave itself: under this
# check's always-idle fake the village starves before the stop (all 10 died
# at tick 260 — hunger +1/tick, 3 berries at spawn, idle-only model; GOAL
# outcome 6 makes that the correct behaviour, verified live 2026-12-20), so
# "everybody alive" is unreachable on a correct product. What resume must
# not do is kill or revive anyone the autosave did not: the dead set and
# the villagers it holds must match the document exactly.
printf '%s' "$post" | jq -e --slurpfile doc "$latest" '
	([.villagers[] | select(.health <= 0) | .name] | sort) ==
	($doc[0].villagers | map(select(.health <= 0) | .name) | sort)' >/dev/null \
	|| die "resume lost villagers' needs (the dead set differs from the autosave)"
printf '%s' "$post" | jq -e '[.villagers[] | has("memories") and has("relations")] | all' >/dev/null \
	|| die "resume lost memories/relationships"
sleep 3
posttick2=$(curl -sf "http://localhost:$RPORT/api/state" | jq -r '.tick')
[ "$posttick2" -ge "$posttick" ] || die "the world stopped after resume ($posttick -> $posttick2)"
ok "resume: day $postday, tick $posttick (>= autosave $autotick), 10 villagers, memories/relations kept, world running"

# Goal 2's exact replay holds from the autosave — and never calls a model
# (replay has no model flag; exit 0 + `replay ok` is the proof).
"$BIN" replay "$latest" >/tmp/opencode/g3-m7-replay.log 2>&1 \
	|| { sed -n '1,5p' /tmp/opencode/g3-m7-replay.log >> "$R"; die "replay of the autosave failed"; }
grep -q "replay ok" /tmp/opencode/g3-m7-replay.log || die "replay did not print 'replay ok'"
ok "replay of the newest autosave: replay ok (never calls a model)"

printf 'G3M7.sh: PASS (all checks)\n' | tee -a "$R"
