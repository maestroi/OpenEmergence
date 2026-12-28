#!/bin/sh
# checks/families-old.sh — GOAL outcome 8: old villages get families
# too. A save from before family names (0.8.0 and 0.9.0 fixtures)
# loads; its people get names as far as the book still knows, a
# couple and its children at home share one, and it goes on from
# there. Go tests only.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestFamiliesOldSave$' -count=1 -v || exit 1
go test ./internal/sim -run '^TestFamiliesBookWithoutFamilies$' -count=1 -v
