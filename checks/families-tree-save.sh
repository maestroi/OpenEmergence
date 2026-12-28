#!/bin/sh
# checks/families-tree-save.sh — GOAL.md outcome 9, in full: the
# tree survives the book forgetting the long dead (the family and
# its links stay, a forgotten person shows as "somebody"), and
# save, load and replay keep the tree exactly. A book replayed from
# a pre-goal save builds the tree as it goes, and the API serves it.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run 'TestFamilyTreeSurvivesForgetOld|TestFamilyTreeSaveLoadReplay|TestFamilyTreeOldBook' -count=1 -v || { echo "FAIL: the tree does not survive forgetting, saving or loading"; exit 1; }
go test ./cmd/openemergence -run '^TestFamilyTreeAPI$' -count=1 -v || { echo "FAIL: the family tree API"; exit 1; }
echo "PASS: family tree survives forgetting and save, load and replay (outcome 9)"
