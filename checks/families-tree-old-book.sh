#!/bin/sh
# checks/families-tree-old-book.sh — the family tree of a village saved
# by the previous version (commit 4bf86ec, seed 1, day 100, families
# stripped): the Nym tree puts Tsee beside Ituopo in one generation,
# with their children Krino and Dseizu directly below them, as in a
# native save. Runs TestFamilyTreeOldBookPartnersBeside.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestFamilyTreeOldBookPartnersBeside$' -count=1 -v || { echo "FAIL: a pre-goal save's tree does not put partners beside each other"; exit 1; }
echo "PASS: families-tree-old-book (partners beside each other, children below, from a pre-goal save)"
