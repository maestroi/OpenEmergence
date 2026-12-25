#!/bin/sh
# checks/G6M2.sh — goal-6 M2 yardstick: needs shown per villager (ACCEPTANCE
# M2 + GOAL "How a person uses it"). Tapping a villager shows what comes first
# for it now and why — GOAL's own words: `hungry (82): walking to the
# storehouse, 23 food there` / `building the house: fed, food for 3 days in
# store` — the selected-villager panel shows the full line and the villager
# list the same short, in the desktop AND the phone layout, through the real
# `web/app.js`; `run` prints the focus line for the feed's villagers and
# `/api/state` carries it per villager (full + short). Red until M2 closes.
# Headless, stub only; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G6M2.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G6M2.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g6m2
W=/tmp/opencode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

# 1. run prints the focus line in GOAL's words.
# T3c re-record (2026-12-24): the rules-less world lives by thriving now and
# is well fed — seed-1 @1440 ends at night with every line `sleeping: …`, so
# the GOAL forms no longer appear there (measured: 0 matching lines at HEAD~1
# too, a stale golden pinning the old ask-driven defaults). The yardstick
# measures the ask-driven world those forms live in, pinned as G4M6.sh does
# (shifts 0, storehouse_cap 100, catch_fish 1); the assertion is unchanged.
printf '%s\n' '{"rules":[{"name":"shifts","value":0},{"name":"storehouse_cap","value":100},{"name":"catch_fish","value":1},{"name":"layout","value":0}]}' \
	> "$W/oe-g6m2-rules.json" || die "could not write the rules pin"
"$BIN" run --seed 1 --ticks 1440 --rules "$W/oe-g6m2-rules.json" > "$W/oe-g6m2-run.log" 2>&1 || die "run failed"
grep -qE '^focus: [A-Za-z]+: (hungry \([0-9]+\)|building the house)' "$W/oe-g6m2-run.log" \
	|| die "run prints no focus line in GOAL's words (ACCEPTANCE M2)"
ok "run prints the focus line (hungry (N): … / building the house: …)"

# 2. /api/state carries it per villager (full + short).
cat > "$W/oe-g6m2-assert.sh" <<'EOF'
curl -s "$OE_PROBE_URL/api/state" > /tmp/opencode/oe-g6m2-state.json
jq -e 'all(.villagers[]; (.focus.full|type=="string" and length>0) and (.focus.short|type=="string" and length>0))' /tmp/opencode/oe-g6m2-state.json >/dev/null
EOF
tools/oe-probe "$BIN" serve --seed 1 --port 8967 -- "$W/oe-g6m2-assert.sh" \
	|| die "/api/state villagers lack focus:{full,short} (ACCEPTANCE M2)"
ok "/api/state carries the per-villager focus (full + short)"

# 3. The real web/app.js shows it: selected panel = full, list = short,
#    desktop and phone.
name=$(jq -r '.villagers[]|select(.id==2).name' "$W/oe-g6m2-state.json")
full=$(jq -r '.villagers[]|select(.id==2).focus.full' "$W/oe-g6m2-state.json")
short=$(jq -r '.villagers[]|select(.id==2).focus.short' "$W/oe-g6m2-state.json")
[ -n "$name" ] && [ "$name" != "null" ] || die "no villager id 2 in the captured state"
node tools/oe-mapshot web/app.js "$W/oe-g6m2-state.json" --click vrow-2 \
	| jq -e --arg f "$full" --arg s "$short" '
	((.texts["sel"] // "") | contains($f)) and ((.texts["villager-list"] // "") | contains($s))' \
	> /dev/null \
	|| die "the desktop selected panel does not show the focus line / the list the short ($name: $full)"
ok "the desktop panel shows the focus line and the list the short"
node tools/oe-mapshot web/app.js "$W/oe-g6m2-state.json" --width 390 --height 844 --click vrow-2 \
	| jq -e --arg f "$full" --arg s "$short" '
	((.texts["sel"] // "") | contains($f)) and ((.texts["villager-list"] // "") | contains($s))' \
	> /dev/null \
	|| die "the phone layout does not show the focus line / the short ($name)"
ok "the phone layout shows the same focus line and short"

printf 'G6M2.sh: PASS (all checks)\n' | tee -a "$R"
