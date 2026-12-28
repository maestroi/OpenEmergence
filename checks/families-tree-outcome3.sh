#!/bin/sh
# checks/families-tree-outcome3.sh — GOAL.md outcome 3: for every
# family alive on day 400 the tree has everybody who ever had the
# name, each once, each child under its parents, with two partners
# and with people who married in. The biggest family of a 400-day
# village has at least four generations and at least 25 people.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run 'TestFamilyTreeTwelveVillages|TestFamilyTreeTwoPartnersAndMarriedIn|TestFamilyTreeDepthAndPeople' -count=1 -v || { echo "FAIL: the family tree is not right over the twelve villages"; exit 1; }
echo "PASS: family tree right over the twelve villages (outcome 3)"
