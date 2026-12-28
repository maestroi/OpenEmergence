#!/bin/sh
# checks/families-twelve-sweep.sh — the five 400-day family tests over the
# twelve villages (outcomes 1 to 3) must pass together in at most 90
# seconds, the bound GOAL.md sets for a 12-village sweep on 4 cores.
# Each test used to play the same twelve villages from scratch, so the
# five together took more than two minutes on an 8-core machine and the
# whole internal/sim suite blew the 20-minute test timeout on a 4-core
# CI runner (run 52286669632: parts 2, 3 and 4, all through verify.sh).
# One sweep of the twelve villages, shared, keeps every assertion and
# fits the bound. Headless, stub only; artifacts under /tmp/opencode.
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode
start=$(date +%s)
go test ./internal/sim -run 'TestFamiliesNamesTwelveVillages|TestFamiliesFeedTwelveVillages|TestFamilyTreeTwelveVillages|TestFamilyTreeTwoPartnersAndMarriedIn|TestFamilyTreeDepthAndPeople' -count=1 -v > /tmp/opencode/families-twelve-sweep.log 2>&1 \
	|| { echo "FAIL: the twelve-village family tests do not pass"; tail -20 /tmp/opencode/families-twelve-sweep.log; exit 1; }
elapsed=$(( $(date +%s) - start ))
echo "the five twelve-village family tests took ${elapsed}s"
[ "$elapsed" -le 90 ] || { echo "FAIL: the twelve-village family tests took ${elapsed}s, want at most 90s (the GOAL bound for a 12-village sweep)"; exit 1; }
echo "families-twelve-sweep.sh: PASS"
