#!/bin/sh
# checks/discoveries-old.sh — GOAL outcome 5 (old villages work): a save
# from before life stories existed (no life book) loads without error;
# what already stood counts as found, saying "before day 41" for a
# 40-day village. Go test only, stub brain.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestDiscoveriesFromBefore$' -count=1 -v
