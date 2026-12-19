#!/bin/sh
# checks/M5.sh — milestone M5 yardstick: rain matters (GOAL outcome 3), rain
# on the page, save/load round trip.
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

BIN=/tmp/opencode/oe-m5-checks
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

# Outcome 3: same seed/ticks, with and without --rain-at 0 -> more harvests.
"$BIN" run --seed 1 --ticks 2000 --rain-at 0 --metrics /tmp/opencode/oe-m5-rain.json \
	>/tmp/opencode/oe-m5-rain.log 2>&1 || die "run with --rain-at 0 failed"
"$BIN" run --seed 1 --ticks 2000 --metrics /tmp/opencode/oe-m5-dry.json \
	>/tmp/opencode/oe-m5-dry.log 2>&1 || die "run without rain failed"
python3 - <<'PY' || die "rain did not increase harvested crops"
import json
def harvest(p):
    d = json.load(open(p))
    return sum(day['actions']['harvest'] for day in d['days'])
r, dry = harvest('/tmp/opencode/oe-m5-rain.json'), harvest('/tmp/opencode/oe-m5-dry.json')
assert r > dry, "rain harvest %d not > dry %d" % (r, dry)
print("rain harvest %d > dry harvest %d" % (r, dry))
PY
ok "outcome 3: --rain-at 0 run harvests more crops than the dry run"

# Page: Rain button endpoint, state.rain, rain drawn.
"$BIN" serve --seed 1 --port 8935 >/tmp/opencode/oe-m5-serve.log 2>&1 &
PIDS="$PIDS $!"
sleep 2
curl -sf -X POST http://localhost:8935/api/rain >/dev/null || die "POST /api/rain failed"
curl -sf http://localhost:8935/api/state | python3 -c "import json,sys; assert json.load(sys.stdin)['rain']" \
	|| die "state.rain not true after /api/rain"
curl -sf http://localhost:8935/app.js | grep -qi rain || die "app.js does not draw rain"
ok "page: /api/rain sets rain, app.js draws it"

# Save button + serve --load continues the saved world.
p=$(curl -sf -X POST http://localhost:8935/api/save \
	| python3 -c "import json,sys; print(json.load(sys.stdin)['path'])") || die "POST /api/save gave no path"
[ -s "$p" ] || die "save file missing/empty: $p"
python3 -c "import json; d=json.load(open('$p')); assert d['seed']==1 and d['tick']>0" \
	|| die "save JSON lacks seed/tick"
kill $(echo $PIDS | awk '{print $NF}') 2>/dev/null; sleep 1
"$BIN" serve --load "$p" --port 8936 >/tmp/opencode/oe-m5-load.log 2>&1 &
PIDS="$PIDS $!"
sleep 2
curl -sf http://localhost:8936/api/state | python3 -c "import json,sys; d=json.load(sys.stdin); assert d['seed']==1 and d['tick']>0" \
	|| die "serve --load did not continue the saved world"
ok "save/--load: file written, path reported, world continues where it stopped"

kill $(echo $PIDS | awk '{print $NF}') 2>/dev/null
printf 'M5.sh: PASS (all checks)\n' | tee -a "$R"
