#!/bin/sh
# checks/react-save.sh — GOAL outcome 8 with the rule on: save, load
# and replay are exact, also when saved while people walk to somebody
# and stand together there, and visitors reach the grave, the parents'
# home and the burned building.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
R="$EV/react-save.txt"; : > "$R"
go test ./internal/sim -run '^TestReact(DeathGoesToGrave|BirthGoesHome|FireGoesToBurnedBuilding|FireFarAwayGoesToRuin|FireRuinFindsResidents|Exclusions|ExcludedCarerAndSchoolMorning|AffectedKeepItOnMind|SavesMidTrip|SavesMidWalk|Replays)$' -count=1 -v 2>&1 | tee -a "$R" > /tmp/opencode/react-save.out
for t in TestReactDeathGoesToGrave TestReactBirthGoesHome TestReactFireGoesToBurnedBuilding TestReactFireFarAwayGoesToRuin TestReactFireRuinFindsResidents TestReactExclusions TestReactExcludedCarerAndSchoolMorning TestReactAffectedKeepItOnMind TestReactSavesMidTrip TestReactSavesMidWalk TestReactReplays; do
  grep -q "^--- PASS: $t" /tmp/opencode/react-save.out || exit 1
done
echo "react-save: PASS"
