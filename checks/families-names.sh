#!/bin/sh
# checks/families-names.sh — GOAL outcome 1: names pass on and die out.
# Day 0 has 20 families, day 400 has 5-12 alive with the biggest at
# 6-16, every person has a family, and every child has the name both
# parents had on the day it was born. Twelve villages, seeds 1-12,
# stub brain, default rules, map 64, 400 days. Go tests only.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestFamiliesDay0$' -count=1 -v || exit 1
go test ./internal/sim -run '^TestFamiliesNamesTwelveVillages$' -count=1 -v
