#!/bin/sh
# checks/lands-bridge-cache.sh — the lands() cache (speed.go) is keyed on
# the tiles, but a bridge square finished through bridgeWork changes
# passability without changing any tile. If the cache is not dropped
# when a square stands, the two shores stay in separate lands in the
# unloaded world while a save and load, starting with an empty cache,
# joins them — the first save/load divergence of the post-build round.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
R="$EV/lands-bridge-cache.txt"; : > "$R"
go test ./internal/sim -run '^TestBridgeLands' -count=1 -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestBridgeLandsCacheDroppedWhenSquareStands' || exit 1
echo "lands-bridge-cache: PASS"
