#!/bin/sh
# checks/discoveries-persist.sh — GOAL outcome 3 (found stays found):
# the house found on day 3 keeps its day after a save and load, when the
# building has been taken away, and on day 200. Go test only, stub brain.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestDiscoveriesSurviveSaveAndLoss$' -count=1 -v
