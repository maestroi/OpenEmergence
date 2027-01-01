#!/bin/sh
# checks/homes-split-household.sh — a household split across present
# homes (one member housed, another outside) is housed together when
# a present home fits it once the people without family there give
# way; it is neither split by restoring each member's own present
# home nor evicted whole to sleep outside, which blocks births and
# moves every exact-state pin. Pins
# TestHomesSplitPresentCoupleHousedTogether and the twelve-village
# housing proof it guards.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/homes-split-household.txt"; : > "$R"
go test ./internal/sim -run '^TestHomesSplitPresentCoupleHousedTogether$|^TestHomesOutcomes12$' -count=1 -v -timeout 20m >"$R" 2>&1 || exit 1
for t in TestHomesSplitPresentCoupleHousedTogether TestHomesOutcomes12; do
	grep -q "^--- PASS: $t" "$R" || exit 1
done
echo "homes-split-household: PASS"
