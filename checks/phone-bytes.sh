#!/bin/sh
# checks/phone-bytes.sh — what a phone downloads, with an empty cache: at most
# 7 MB in the first 20 seconds and 1 MB a minute after that, on a town of 200
# days. And what it puts together from that is the village the server has.
# With the 3D models in ./3dassets (OE_3DASSETS) it measures both pages, without
# them only the 2D page.
set -u
cd "$(dirname "$0")/.." || exit 1
TMP=$(mktemp -d) || exit 1
die() { printf 'FAIL: %s\n' "$1"; exit 1; }
trap 'for f in "$TMP"/pid*; do [ -f "$f" ] && kill "$(cat "$f")" 2>/dev/null; done; rm -rf "$TMP"' EXIT
MODELS=${OE_3DASSETS:-$PWD/3dassets}
NODE=$(command -v node) || die "node not available"
CHROME=${CHROME:-$HOME/.local/bin/chrome-headless-shell}
[ -x "$CHROME" ] || CHROME=$(command -v google-chrome chromium | head -1)
[ -x "$CHROME" ] || die "no browser at $CHROME (set CHROME)"
unset OPENEMERGENCE_PAGE OPENEMERGENCE_ADMIN_PASSWORD
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
if [ -d "$MODELS" ]; then python3 tools/pack-3d-models.py "$MODELS" "$TMP/models" || die "tools/pack-3d-models.py"; fi
OE_3DASSETS="$TMP/models"; export OE_3DASSETS
"$TMP/oe" run --seed 42 --ticks 28800 --llm stub --save "$TMP/w.json" >/dev/null 2>&1 || die "no world to serve"
for p in 8904 8909; do
	(cd "$TMP" && exec ./oe serve --load w.json --port $p --llm stub --autosave a$p --saves s$p >log$p 2>&1) & echo $! > "$TMP/pid$p"
done
for p in 8904 8909; do for _ in 1 2 3 4 5 6 7 8 9 10; do curl -s -o /dev/null "http://localhost:$p/api/state" && break; sleep .5; done; done
"$NODE" checks/same-state.mjs 8909 || exit 1
bad=0
"$NODE" checks/phone-bytes.mjs "$CHROME" 8904 30 /classic > "$TMP/2d" & two=$!
if [ -d "$MODELS" ]; then "$NODE" checks/phone-bytes.mjs "$CHROME" 8904 30 /game || bad=1; else echo "no models at $MODELS: only the 2D page"; fi
wait $two || bad=1
cat "$TMP/2d"
exit $bad
