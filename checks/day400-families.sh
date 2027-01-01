#!/bin/sh
# checks/day400-families.sh — the day-400 families line of TRY-IT.md
# (goal-14 M9) must say what the village it describes really shows.
# The village is seed 1, 57600 ticks, --llm stub, with the four rules
# that keep it the short-lived day-400 village: life_days 120,
# child_days 12, spread_day 0 and own_plans 0. (life_days + child_days
# alone give 8 alive / 12 died out; own_plans 0 alone gives
# 10 / 10; the default gives 9 / 11. All four together give
# 20 families, 7 alive and 13 died out — measured on this tree.)
# Serves the save paused and reads /api/families, then checks the
# guide against the same numbers.
set -u
cd "$(dirname "$0")/.." || exit 1
TMP=$(mktemp -d); PORT=${PORT:-8978}; S="http://localhost:$PORT"
SERVE=
trap '[ -n "$SERVE" ] && kill "$SERVE" 2>/dev/null; rm -rf "$TMP"' EXIT
die() { echo "FAIL: $1"; exit 1; }
go build -o "$TMP/oe" ./cmd/openemergence || die "go build failed"
printf '{"rules":[{"name":"life_days","value":120},{"name":"child_days","value":12},{"name":"spread_day","value":0},{"name":"own_plans","value":0}]}\n' > "$TMP/day400-families.json"
"$TMP/oe" run --seed 1 --ticks 57600 --llm stub --rules "$TMP/day400-families.json" --save "$TMP/day400.json" >/dev/null 2>&1 || die "the day-400 village could not be played"
"$TMP/oe" serve --load "$TMP/day400.json" --port "$PORT" --llm stub >"$TMP/log" 2>&1 & SERVE=$!
i=0; until curl -sf "$S/api/state" >/dev/null; do i=$((i+1)); [ $i -lt 50 ] || die "no server: $(tail -3 "$TMP/log")"; sleep 0.2; done
curl -sf -X POST "$S/api/pause" >/dev/null || die "the server would not pause"
COUNTS=$(curl -sf "$S/api/families" | python3 -c "import json,sys; d=json.load(sys.stdin); print(len(d['families']), sum(1 for f in d['families'] if not f['died_out']), sum(1 for f in d['families'] if f['died_out']))") || die "no /api/families"
[ "$COUNTS" = "20 7 13" ] || die "the day-400 families are not 20 total / 7 alive / 13 died out: $COUNTS"
grep -q '7 alive · 13 died out' TRY-IT.md || die "TRY-IT does not say '7 alive · 13 died out'"
grep -q '9 alive · 11 died out' TRY-IT.md && die "TRY-IT still says '9 alive · 11 died out' for the day-400 village"
kill "$SERVE" 2>/dev/null; SERVE=
echo "PASS: day-400 families are 20 total / 7 alive / 13 died out, and TRY-IT says so"
