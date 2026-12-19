#!/bin/sh
# checks/M1.sh — goal-2 M1 yardstick: the real PixiJS village (MVP).
# GOAL.md Success 1 + ACCEPTANCE M1: vendored pixi.min.js + LICENSE committed,
# the page draws with PIXI.Application/Graphics/Text/Container, goal 1's plain
# canvas + look-alikes gone, no package.json, no runtime CDN URL, and the
# headless page shows the map (tile-pixel census — LESSONS: a colour-count
# census alone cannot see the map) with 10 named villagers in /api/state.
# Green against the current build (M1 closed). Headless, no human action;
# artifacts under /tmp/opencode; report to $(git rev-parse --git-dir)/openloop-evidence/M1.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/M1.txt"
: > "$R"
PIDS=""
cleanup() { for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-m1-g2
PORT=8971

# Static shape. PLAN Rulings: getContext/CDN assertions scope to the
# hand-written files; web/vendor/ is exempt by construction.
[ -s web/vendor/pixi.min.js ] || die "web/vendor/pixi.min.js missing or empty"
[ -s web/vendor/LICENSE ] || die "web/vendor/LICENSE missing or empty"
[ ! -e package.json ] || die "package.json must not exist (no Node toolchain)"
grep -q "PIXI.Application" web/app.js || die "app.js has no PIXI.Application"
grep -q "PIXI.Graphics" web/app.js || die "app.js has no PIXI.Graphics"
grep -q "PIXI.Text" web/app.js || die "app.js has no PIXI.Text"
grep -q "PIXI.Container" web/app.js || die "app.js has no PIXI.Container"
! grep -q "getContext" web/index.html web/app.js || die "getContext in hand-written web files"
! grep -rqE "cdn|unpkg|jsdelivr|https?://" web/index.html web/app.js \
	|| die "CDN URL in hand-written web files"
ok "static: vendor pixi.min.js + LICENSE; PIXI.* in app.js; no package.json, no getContext/CDN"

go build -o "$BIN" ./cmd/openemergence || die "go build ./cmd/openemergence failed"
ok "go build ./cmd/openemergence"

if curl -sf --max-time 1 "http://localhost:$PORT/" >/dev/null 2>&1; then
	die "port $PORT already in use (stale serve?)"
fi
"$BIN" serve --seed 1 --port "$PORT" >/tmp/opencode/oe-m1-g2.log 2>&1 &
PIDS="$PIDS $!"
sleep 2
head -1 /tmp/opencode/oe-m1-g2.log | grep -q '^seed 1$' || die "first log line is not 'seed 1'"
grep -q "^open http://localhost:$PORT" /tmp/opencode/oe-m1-g2.log || die "no open line"
curl -sf "http://localhost:$PORT/api/state" \
	| python3 -c "import json,sys; d=json.load(sys.stdin); assert len(d['villagers'])==10 and all(v['name'] for v in d['villagers'])" \
	|| die "/api/state: not 10 named villagers"
ok "serve --seed 1: seed line, open line, 10 named villagers in /api/state"

/home/openloop/.local/bin/chrome-headless-shell --headless --disable-gpu --no-sandbox \
	--screenshot=/tmp/opencode/oe-m1-g2.png --window-size=1280,800 "http://localhost:$PORT/" \
	>/dev/null 2>&1 || die "headless screenshot failed"
census=$(python3 - <<'PY'
from PIL import Image
im = Image.open('/tmp/opencode/oe-m1-g2.png').convert('RGB')
px = list(im.getdata())
grass = sum(1 for p in px if p == (0x3a, 0x7d, 0x2c))
tree  = sum(1 for p in px if p == (0x1f, 0x4d, 0x1f))
water = sum(1 for p in px if p == (0x2b, 0x5f, 0x8a))
assert grass > 100000, "grass pixels %d" % grass
assert tree > 100, "tree pixels %d" % tree
assert water > 100, "water pixels %d" % water
print("grass %d tree %d water %d colours %d" % (grass, tree, water, len(set(px))))
PY
) || die "census: map not drawn"
printf 'census: %s\n' "$census" >> "$R"
ok "census: map drawn (grass/tree/water tile pixels, not a colour count)"

kill $(echo $PIDS | awk '{print $NF}') 2>/dev/null
sleep 1
! curl -sf --max-time 2 "http://localhost:$PORT/" >/dev/null \
	|| die "port still accepts connections after SIGTERM"
ok "stop: SIGTERM closes the port"

printf 'M1.sh: PASS (all checks)\n' | tee -a "$R"
