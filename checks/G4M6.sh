#!/bin/sh
# checks/G4M6.sh — goal-4 M6 yardstick: bad proposals refused. GOAL outcome 3
# / ACCEPTANCE M6: serve against a fake OpenAI server (never a real model)
# whose day plan proposes on water, in trees, >12 tiles from the storehouse,
# without materials and on top of another site — every one refused with a
# reason in the feed, the world keeps running, and at most 2 sites are open at
# once. cmd TestBadProposals pins the engine side (literal name, httptest fake
# inside the test); this script adds the served leg: targets are read from the
# live seed-1 map (never hard-coded — goal 4's rock outcrops shift terrain),
# the fake alternates a bad-placement plan and an overlapping fishing-hut plan
# (a hut needs 8 wood + 0 stone, which the stock 10-wood storehouse can pay,
# so sites really open and the overlap/cap clauses bind). Proposal steps
# target "<kind>,<x>,<y>" (the contract M6 wires). Red until M6 closes.
# Headless, no human action; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G4M6.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G4M6.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g4-m6
PORT=8945   # serve
FAKE=8946   # fake OpenAI server
PRE=8947    # short probe that reads the map for proposal targets
for p in "$PORT" "$FAKE" "$PRE"; do
	curl -sf --max-time 1 "http://localhost:$p/" >/dev/null 2>&1 \
		&& die "port $p already in use (stale server?)"
done

# The engine side as a cmd unit test with the in-test httptest fake.
go test ./cmd/openemergence -run 'TestBadProposals$' -count=1 -v \
	>/tmp/opencode/g4-m6-unit.log 2>&1 \
	|| { sed -n '1,8p' /tmp/opencode/g4-m6-unit.log >> "$R"; die "go test cmd: TestBadProposals missing or not passing"; }
grep -q -- '--- PASS: TestBadProposals' /tmp/opencode/g4-m6-unit.log \
	|| die "go test cmd: TestBadProposals did not report PASS"
ok "cmd unit gate: TestBadProposals"

go build -o "$BIN" ./cmd/openemergence || die "go build failed"

# Read the live seed-1 map and pick the proposal targets (water, tree, >12
# tiles from the storehouse — the field proxy until a storehouse stands —,
# and three buildable grass tiles near the storehouse).
cat >/tmp/opencode/g4-m6-pre.sh <<'SH'
set -u
curl -sf "$OE_PROBE_URL/api/state" > /tmp/opencode/g4-m6-state0.json || exit 1
python3 - <<'PY'
import json
s = json.load(open('/tmp/opencode/g4-m6-state0.json'))
t, W = s['tiles'], 64
xy = lambda i: [i % W, i // W]
water = next(i for i, v in enumerate(t) if v == 2)
tree  = next(i for i, v in enumerate(t) if v == 1)
sh = next(((b['x'], b['y']) for b in (s.get('buildings') or [])
           if b.get('kind') == 'storehouse'), (30, 30))
far = next(i for i, v in enumerate(t)
           if v != 2 and max(abs(i % W - sh[0]), abs(i // W - sh[1])) > 14)
def buildable(i):
    x, y = i % W, i // W
    if t[i] != 0 or max(abs(x - sh[0]), abs(y - sh[1])) > 12:
        return False
    return all(t[(y + dy) * W + (x + dx)] == 0
               for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1))
               if 0 <= (y + dy) < W and 0 <= (x + dx) < W)
good = [i for i in range(len(t)) if buildable(i)]
assert len(good) >= 3, 'no buildable tiles near the storehouse'
json.dump({'water': xy(water), 'tree': xy(tree), 'far': xy(far),
           'g1': xy(good[0]), 'g2': xy(good[len(good) // 2]), 'g3': xy(good[-1])},
          open('/tmp/opencode/g4-m6-targets.json', 'w'))
PY
SH
tools/oe-probe "$BIN" serve --seed 1 --port "$PRE" -- /tmp/opencode/g4-m6-pre.sh >/dev/null 2>&1 \
	|| die "could not read the seed-1 map for proposal targets"
[ -f /tmp/opencode/g4-m6-targets.json ] || die "targets not written"
ok "proposal targets read from the live map: $(cat /tmp/opencode/g4-m6-targets.json)"

# The fake OpenAI server: every ask gets the next bad-proposal plan (odd:
# water/tree/far houses — refused on placement and for lack of stone; even:
# fishing huts on g1, g1 again (overlap), g2, g3 (the 2-site cap)).
cat >/tmp/opencode/g4-m6-fake.py <<'PY'
import json, sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
TGT = '/tmp/opencode/g4-m6-targets.json'
n = [0]
class H(BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_POST(self):
        self.rfile.read(int(self.headers.get('Content-Length', 0)))
        n[0] += 1
        try:
            g = json.load(open(TGT))
            if n[0] % 2:
                steps = ['house,%d,%d' % tuple(g['water']),
                         'house,%d,%d' % tuple(g['tree']),
                         'house,%d,%d' % tuple(g['far'])]
            else:
                steps = ['fishing_hut,%d,%d' % tuple(g['g1']),
                         'fishing_hut,%d,%d' % tuple(g['g1']),
                         'fishing_hut,%d,%d' % tuple(g['g2']),
                         'fishing_hut,%d,%d' % tuple(g['g3'])]
            content = json.dumps({'goal': 'build',
                'steps': [{'action': 'propose', 'target': s, 'why': 'the village needs it'} for s in steps]})
        except Exception:
            content = json.dumps({'goal': 'wait', 'steps': []})
        body = json.dumps({'choices': [{'message': {'content': content}}]}).encode()
        self.send_response(200)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(body)))
        self.end_headers()
        self.wfile.write(body)
ThreadingHTTPServer(('127.0.0.1', int(sys.argv[1])), H).serve_forever()
PY
python3 /tmp/opencode/g4-m6-fake.py "$FAKE" >/dev/null 2>&1 &
FAKEPID=$!
trap 'kill "$FAKEPID" 2>/dev/null' EXIT

# The served leg: the fake proposes; every bad proposal is refused with a
# reason in the feed, ticks keep landing, at most 2 sites stay open.
cat >/tmp/opencode/g4-m6-assert.sh <<'SH'
set -u
T0=$(curl -sf "$OE_PROBE_URL/api/state" | jq -r '.tick')
refus=-1
for i in $(seq 1 90); do
	curl -sf "$OE_PROBE_URL/api/state" > /tmp/opencode/g4-m6-state.json || exit 1
	refus=$(jq '[.feed[]? | select(test("refus"; "i"))] | length' /tmp/opencode/g4-m6-state.json)
	[ "$refus" -ge 3 ] && break
	sleep 1
done
[ "$refus" -ge 3 ] || { echo "FAIL: fewer than 3 refusal lines in the feed (got $refus)"; exit 1; }
T1=$(jq -r '.tick' /tmp/opencode/g4-m6-state.json)
[ "$T1" -gt "$T0" ] || { echo "FAIL: the world stopped running (tick $T0 -> $T1)"; exit 1; }
jq -e '.village.sites != null and (.village.sites | type == "array") and (.village.sites | length) <= 2' \
	/tmp/opencode/g4-m6-state.json >/dev/null \
	|| { echo "FAIL: more than 2 open sites or no village.sites: $(jq -c '.village // null' /tmp/opencode/g4-m6-state.json)"; exit 1; }
echo "PASS: $refus refusals in the feed, tick $T0 -> $T1, sites $(jq -c '[.village.sites[].kind]' /tmp/opencode/g4-m6-state.json)"
exit 0
SH
# T3a re-record (2026-12-24): a rules-less world now lives by
# rules/thriving.json (shifts on; shiftTick replaces the event asks, so the
# fake model is never asked for plans). This yardstick measures the ask-driven
# world the old defaults gave — the same world the cmd unit gate above pins
# in-test — so the served leg pins the pre-T3a rules here (shifts 0,
# storehouse_cap 100, catch_fish 1). Every assertion is unchanged.
printf '%s\n' '{"rules":[{"name":"shifts","value":0},{"name":"storehouse_cap","value":100},{"name":"catch_fish","value":1},{"name":"layout","value":0}]}' \
	>/tmp/opencode/g4-m6-rules.json || die "could not write the rules pin"
tools/oe-probe "$BIN" serve --seed 1 --port "$PORT" \
	--rules /tmp/opencode/g4-m6-rules.json \
	--llm "http://localhost:$FAKE" --model fake -- /tmp/opencode/g4-m6-assert.sh >>"$R" 2>&1 \
	|| die "bad proposals not refused, or the world broke (see report)"
ok "bad proposals refused with reasons, world keeps running, <=2 open sites"

printf 'G4M6.sh: PASS (all checks)\n' | tee -a "$R"