#!/bin/sh
# checks/families-feed.sh — GOAL outcome 2: the feed tells it. Every
# family that died out in 400 days has exactly one feed line, on the
# day its last one died, with that person's name. Twelve villages,
# seeds 1-12, stub brain, default rules, map 64. Go tests only.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestFamiliesFeedTwelveVillages$' -count=1 -v
