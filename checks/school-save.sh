#!/bin/sh
# checks/school-save.sh — GOAL outcome 8, the home half: a child partly
# taught at home keeps its days in a save and in the state hash, and goes
# on exactly from a load. Go tests only.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestSchoolSavesHomeProgress$' -count=1 -v 2>&1 | grep -q '^--- PASS: TestSchoolSavesHomeProgress' || exit 1
echo "school-save: PASS"
