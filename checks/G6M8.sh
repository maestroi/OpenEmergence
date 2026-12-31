#!/bin/sh
# checks/G6M8.sh — goal-6 M8 yardstick: it can still go wrong (ACCEPTANCE
# M8 + GOAL outcome 7). With --resource-scale 0.5 and no fish (catch_fish 0) the village shrinks and the
# day-by-day report says why: every death line names what the villager was
# doing, how far it was from food, and how much food was in store — the
# report form pinned here is
# `Name: died (starved: was <action> <N> tiles from food, <M> food in store)`.
# Red until M8 closes. Headless, stub only; artifacts under /tmp/opencode;
# report to $(git rev-parse --git-dir)/openloop-evidence/G6M8.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G6M8.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g6m8
W=/tmp/opencode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
printf '{"rules": [{"name": "catch_fish", "value": 0}, {"name": "day_talk", "value": 0}]}\n' > "$W/oe-g6m8-nofish.json"

"$BIN" run --seed 1 --ticks 4320 --resource-scale 0.5 \
	--rules "$W/oe-g6m8-nofish.json" \
	--metrics "$W/oe-g6m8.json" > "$W/oe-g6m8-run.log" 2>&1 \
	|| die "the scarce run failed (rc $?)"

pop=$(python3 -c 'import json,sys;d=json.load(open(sys.argv[1]));print(d["days"][-1]["population"])' "$W/oe-g6m8.json")
[ "$pop" -lt 20 ] || die "the scarce village did not shrink: $pop alive at 4320 ticks, want < 20 (ACCEPTANCE M8)"
ok "the scarce village shrinks: $pop alive of 20 (--resource-scale 0.5, no fish)"

total=$(grep -c 'died (' "$W/oe-g6m8-run.log")
[ "$total" -ge 1 ] || die "no death line in the report"
bad=$(grep 'died (' "$W/oe-g6m8-run.log" | { grep -vcE ': died \([a-z]+: was [a-z_]+ [0-9]+ tiles from food, [0-9]+ food in store\)' || true; })
[ "$bad" = "0" ] || die "$bad of $total death lines do not say what the villager was doing, how far from food and how much food in store (ACCEPTANCE M8)"
ok "all $total death lines name the doing, the distance to food and the store (GOAL outcome 7's report)"

printf 'G6M8.sh: PASS (all checks)\n' | tee -a "$R"
