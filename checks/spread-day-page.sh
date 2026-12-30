#!/bin/sh
# checks/spread-day-page.sh — a spread-out day on the page. Seed 1
# played to tick 30 (05:00): early birds are already up, late risers
# still sleep, and the panel's words ("an early bird", "a late
# riser") are in the state the page renders from.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
TMP=$(mktemp -d) || exit 1
R="$EV/spread-day-page.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

PORT=8963
BIN="$TMP/oe-spread-day-page"
PID="$TMP/spread-day-page-serve.pid"
LOG="$TMP/spread-day-page-serve.log"
S="http://localhost:$PORT"
trap '[ -f "$PID" ] && kill "$(cat "$PID")" 2>/dev/null; rm -rf "$TMP"' EXIT

go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" run --seed 1 --ticks 30 --llm stub --save "$TMP/spread-day-30.json" >/dev/null 2>&1 \
	|| die "seed 1 to tick 30 could not be played"

"$BIN" serve --load "$TMP/spread-day-30.json" --port "$PORT" --llm stub >"$LOG" 2>&1 &
echo $! > "$PID"
for _ in 1 2 3 4 5 6 7 8 9 10; do
	if curl -s -o /dev/null "$S/api/state"; then
		curl -s -X POST "$S/api/pause" >/dev/null
		break
	fi
	sleep 1
done
curl -s "$S/api/state" > "$TMP/state.json" || die "no /api/state"
[ -s "$TMP/state.json" ] || die "empty /api/state"

python3 - "$TMP/state.json" <<'PY' || die "state at 05:00 is not spread out"
import json, sys
vs = json.load(open(sys.argv[1]))["villagers"]
asleep = [v for v in vs if v["action"] == "sleep"]
awake = [v for v in vs if v["action"] != "sleep"]
traits = {v.get("trait") for v in vs}
assert asleep, "nobody asleep at 05:00"
assert awake, "nobody awake at 05:00"
assert "an early bird" in traits, f"no early bird in {sorted(t for t in traits if t)}"
assert "a late riser" in traits, f"no late riser in {sorted(t for t in traits if t)}"
print(f"05:00: {len(awake)} awake, {len(asleep)} asleep; traits {sorted(t for t in traits if t)}")
PY

grep -q 'v.trait' web/app.js || die "web/app.js does not show the trait in the panel"
ok "early birds awake and late risers asleep at 05:00, panel shows the trait words"
echo "spread-day-page: PASS"
