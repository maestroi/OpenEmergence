#!/bin/sh
# checks/homes-not-packed.sh — GOAL outcome 3: a stone house holds at most
# 6 people who are not one family and at most 10 of one family, a wooden
# house 5, and nobody lives outside for more than 10 days while the village
# has the wood (and stone) to build. TestHomesOutcomes12 measures the caps
# and the longest outside streak over seeds 1 to 12 to day 200;
# TestStoneHouseCapacities, TestStoneHouseSharedCap and
# TestHomesByFamily pin the two admin rules (10 and 6) and the wooden 5.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/homes-not-packed.txt"; : > "$R"
go test ./internal/sim -run '^TestStoneHouseCapacities$|^TestStoneHouseSharedCap$|^TestHomesByFamily$' -count=1 -v 2>&1 | tee -a "$R" || exit 1
go test ./internal/sim -run '^TestHomesOutcomes12$' -count=1 -v -timeout 20m 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestHomesOutcomes12' || exit 1
echo "homes-not-packed: PASS"
