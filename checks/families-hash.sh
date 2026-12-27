#!/bin/sh
# checks/families-hash.sh — GOAL outcome 7 (it only looks): families
# change nothing in what villagers do. The state-hash pins for seeds
# 1, 2, 3 and 512 at day 130, and the old-save loaded/later/replayed
# hashes, are the ones from before family names. Go tests only.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestLivesChangeNothing$' -count=1 -v
