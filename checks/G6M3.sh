#!/bin/sh
# checks/G6M3.sh — goal-6 M3 yardstick: no avoidable starvation (ACCEPTANCE
# M3 + GOAL outcome 2). `sweep --seeds 1-10 --ticks 4320` with the default
# rules ends with the starved-with-food-in-store column 0 — nobody starves
# while the village has food it could have walked to in time. Red until M3
# closes. Headless, stub only; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G6M3.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G6M3.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g6m3
W=/tmp/opencode
go build -o "$BIN" ./cmd/openemergence || die "go build failed"

printf '[{"name":"default"}]\n' > "$W/oe-g6m3-vary.json"
"$BIN" sweep --vary "$W/oe-g6m3-vary.json" --seeds 1-10 --ticks 4320 --llm stub \
	--out "$W/oe-g6m3.csv" > "$W/oe-g6m3.out" 2> "$W/oe-g6m3.err" \
	|| die "sweep failed (rc $?)"

# The column is 0 …
[ "$(wc -l < "$W/oe-g6m3.csv")" = "2" ] || die "--out holds $(wc -l < "$W/oe-g6m3.csv") lines, want header + 1 row"
sf=$(awk -F, 'NR==2{print $4}' "$W/oe-g6m3.csv")
[ -n "$sf" ] || die "sweep printed no row for the setting"
[ "$sf" = "0" ] || die "starved-with-food-in-store column is $sf, want 0 (ACCEPTANCE M3)"
# … and so is every per-seed count behind it (the row is the sum).
bad=$(grep -E '^default seed [0-9]+: .*starved_food=[1-9]' "$W/oe-g6m3.err")
[ -z "$bad" ] || die "a seed starved with food in store: $bad"
ok "seeds 1-10, 4320 ticks, default rules: starved-with-food-in-store 0 (column and every seed)"

printf 'G6M3.sh: PASS (all checks)\n' | tee -a "$R"
