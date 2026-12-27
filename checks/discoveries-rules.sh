#!/bin/sh
# checks/discoveries-rules.sh — GOAL outcome 4 (only what can happen):
# town 0 drops quarry pit, workshop and town; nature 0 drops henhouse;
# evolve 0 drops stages and well; the count follows, and a finding made
# before a switch-off stays. Go tests only, stub brain.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestDiscoveriesRulesGate$' -count=1 -v || exit 1
go test ./cmd/openemergence -run '^TestDiscoveriesRulesGateAPI$' -count=1 -v
