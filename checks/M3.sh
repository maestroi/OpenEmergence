#!/bin/sh
# checks/M3.sh — goal-2 M3 yardstick: lakes, river, forests.
# GOAL.md "Terrain" is the reference data: 2-4 connected lakes (12-40 water
# tiles), one 1-2-tile river edge-to-opposite-edge with >=2 grass fords,
# 3-6 connected forests (15-60 tree tiles), every grass tile reachable, field
# + starts near the middle on grass, 20 bushes on grass next to a forest, no
# lone water tiles — for seeds 1-20. The sim's Terrain tests (names pinned by
# M3a/M3b) run the rules; run --metrics must report terrain counts; the served
# map must show water and forest tile pixels. Red until M3 closes. Headless,
# no human action; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/M3.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/M3.txt"
: > "$R"
PIDS=""
cleanup() { for p in $PIDS; do kill "$p" 2>/dev/null || true; done; }
trap cleanup EXIT
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-m3-g2
PORT=8973

go build -o "$BIN" ./cmd/openemergence || die "go build failed"

# The Terrain rules for seeds 1-20, as named tests in internal/sim. A missing
# test is a FAIL (go test alone would exit 0 on "no tests to run").
go test ./internal/sim -run 'Terrain' -v -count=1 \
	>/tmp/opencode/oe-m3-g2-test.log 2>&1
for t in TerrainLakes TerrainRiver TerrainNoLoneWater \
	TerrainForests TerrainBushes TerrainReachable; do
	grep -q -- "--- PASS: Test$t" /tmp/opencode/oe-m3-g2-test.log \
		|| { sed -n '1,5p' /tmp/opencode/oe-m3-g2-test.log >> "$R"; \
		     die "go test Terrain: Test$t missing or not passing"; }
done
ok "Terrain rules (seeds 1-20): Lakes, River, NoLoneWater, Forests, Bushes, Reachable all pass"

"$BIN" run --seed 1 --ticks 0 --metrics /tmp/opencode/oe-m3-g2-m.json \
	>/tmp/opencode/oe-m3-g2-run.log 2>&1 \
	|| die "run --seed 1 --ticks 0 --metrics failed"
python3 - <<'PY' >>"$R" 2>&1 || die "metrics JSON lacks terrain counts"
import json
d = json.load(open('/tmp/opencode/oe-m3-g2-m.json'))
t = d.get('terrain')
assert isinstance(t, dict) and t, "no terrain counts in metrics: %r" % (list(d),)
print("terrain counts: %s" % sorted(t))
PY
ok "run --ticks 0 --metrics reports terrain counts"

if curl -sf --max-time 1 "http://localhost:$PORT/" >/dev/null 2>&1; then
	die "port $PORT already in use (stale serve?)"
fi
"$BIN" serve --seed 1 --port "$PORT" >/tmp/opencode/oe-m3-g2.log 2>&1 &
PIDS="$PIDS $!"
sleep 2
curl -sf "http://localhost:$PORT/api/state" \
	| python3 -c "import json,sys; d=json.load(sys.stdin); assert len(d['tiles'])==4096" \
	|| die "/api/state: not 4096 tiles"
# PR #5 atlas census, re-recorded like M1.sh: paused near tick 0 (night tint
# 0x101947 @ .56), expected colours are the night blends of web/art sprites —
# the lake's signature is edges.png row 1, the water frames (`water: 16`):
# water blue (51,158,187) and teals (99,216,209)/(180,241,215); grove.png
# canopies (38,96,84)/(36,72,80) the forest. The old record counted row 0's
# path sand (244,207,135), which the rule `layout` clears once buildings have
# doors. The census window is 1400 px tall so the centered zoom-2 view reaches
# the lake (seed 1's water sits at rows 1-12 and 42-56 of 64); thresholds
# unchanged.
curl -sf -X POST "http://localhost:$PORT/api/pause" >/dev/null || die "pause failed"
/home/openloop/.local/bin/chrome-headless-shell --headless --enable-unsafe-swiftshader --no-sandbox \
	--virtual-time-budget=6000 \
	--screenshot=/tmp/opencode/oe-m3-g2.png --window-size=1280,1400 "http://localhost:$PORT/" \
	>/dev/null 2>&1 || die "headless screenshot failed"
census=$(python3 - <<'PY'
from PIL import Image
im = Image.open('/tmp/opencode/oe-m3-g2.png').convert('RGB')
px = list(im.getdata())
def near(c, t, tol=3):
    return all(abs(a - b) <= tol for a, b in zip(c, t))
def count(ts):
    return sum(1 for p in px if any(near(p, t) for t in ts))
water = count([(31, 84, 122), (53, 109, 132), (88, 120, 135)])
tree  = count([(26, 56, 77), (25, 46, 75)])
assert water > 1000, "water pixels %d (lakes not drawn?)" % water
assert tree > 1000, "tree pixels %d (forests not drawn?)" % tree
print("water %d tree %d" % (water, tree))
PY
) || die "census: landscape not drawn on the served map"
printf 'census: %s\n' "$census" >> "$R"
ok "serve --seed 1 draws the landscape (atlas lake-water/forest pixels at the night blend)"

kill $(echo $PIDS | awk '{print $NF}') 2>/dev/null
printf 'M3.sh: PASS (all checks)\n' | tee -a "$R"
