#!/bin/sh
# checks/homes-stay-near.sh — a household split across present homes
# stays in the home most of it already lives in instead of moving to
# an empty house elsewhere, and a couple split across a present stone
# house and outside is housed together there once the singles give
# way. Moving settled families to new, far houses pushes grown-ups
# beyond the school's reach.
set -eu
cd "$(dirname "$0")/.." || exit 1
go test -run '^(TestHomesSplitHouseholdStaysInPresentHome|TestHomesSplitPresentCoupleInStoneHouse|TestHomesSplitPresentCoupleHousedTogether)$' -count=1 -v ./internal/sim/ 2>&1 | grep -q '^--- PASS: TestHomesSplitHouseholdStaysInPresentHome' || exit 1
go test -run '^(TestHomesSplitHouseholdStaysInPresentHome|TestHomesSplitPresentCoupleInStoneHouse|TestHomesSplitPresentCoupleHousedTogether)$' -count=1 -v ./internal/sim/ 2>&1 | grep -q '^--- PASS: TestHomesSplitPresentCoupleInStoneHouse' || exit 1
echo "homes-stay-near.sh: PASS (all checks)"
