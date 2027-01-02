#!/bin/sh
# checks/homes-demand-builds.sh — GOAL outcome 4: a couple without a house
# of its own makes the village want one, and a house is never ordered
# while a fitting one stands empty. TestHomesShortOnlyWhenNoFittingHouse
# pins the demand rule, TestHousingNeed the two-couples case, and
# TestEvolveUpgradeBeforeANewHouse that an upgrade comes first and a new
# house only when the upgrade cannot be made.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/homes-demand-builds.txt"; : > "$R"
go test ./internal/sim -run '^TestHomesShortOnlyWhenNoFittingHouse$|^TestHousingNeed$|^TestEvolveUpgradeBeforeANewHouse$' -count=1 -v 2>&1 | tee -a "$R" || exit 1
echo "homes-demand-builds: PASS"
