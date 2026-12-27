#!/bin/sh
# checks/discoveries-hash.sh — GOAL outcome 8 (it only looks): the
# state-hash pins for seeds 1, 2, 3 and 512 at day 130 are the ones
# from before the Discoveries page, and reading the list changes no
# hash. Go tests only, stub brain.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestLivesChangeNothing$' -count=1 -v || exit 1
go test ./internal/sim -run '^TestDiscoveriesSurviveSaveAndLoss$' -count=1 -v
