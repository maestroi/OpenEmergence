#!/bin/sh
# checks/families-save.sh — GOAL outcome 9, names only: save, load and
# replay are exact, names included. A village saved and loaded has
# the same book of lives, and a replay of its save ends in the same
# state. Go tests only.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestFamiliesSaveLoadReplay$' -count=1 -v
