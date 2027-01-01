#!/bin/sh
# checks/homes-short-only-homeless.sh — GOAL outcome 4: a house is
# ordered only when a household lacks a fitting one. Households
# with fitting houses but only one free place in all want no
# house: ordering one then (the free<2 rule) builds houses in
# the first days instead of the
# village's other lacks, which moved every exact-state pin, delayed
# discoveries and left no "live near" plan in seeds 1 to 3. Pins
# TestHomesShortOnlyWhenNoFittingHouse and
# TestCampWantsNoHouseWhileFittingHouseStands, and the runs those
# pins guard: near plans begun, seed-6 discovery days and the
# lives/day-talk exact states.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/homes-short-only-homeless.txt"; : > "$R"
go test ./internal/sim -run '^TestHomesShortOnlyWhenNoFittingHouse$|^TestCampWantsNoHouseWhileFittingHouseStands$|^TestOwnPlansPart2KindsBegin$|^TestDiscoveriesSeed6Day100$|^TestLivesChangeNothing$|^TestDayTalkOffIsTheOldGame$' -count=1 -v -timeout 10m >"$R" 2>&1 || exit 1
for t in TestHomesShortOnlyWhenNoFittingHouse TestCampWantsNoHouseWhileFittingHouseStands TestOwnPlansPart2KindsBegin TestDiscoveriesSeed6Day100 TestLivesChangeNothing TestDayTalkOffIsTheOldGame; do
	grep -q "^--- PASS: $t" "$R" || exit 1
done
echo "homes-short-only-homeless: PASS"
