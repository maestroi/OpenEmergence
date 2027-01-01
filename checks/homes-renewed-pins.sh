#!/bin/sh
# checks/homes-renewed-pins.sh — the exact-state pins that family
# housing moved: TestDiscoveriesAPI and TestDiscoveriesRulesGateAPI
# (discovery days), TestReactStateCarriesKindAndMind (the tick a birth
# reaction is in flight) and TestYearsState (the short-lives seed whose
# day 33 still holds old people, children and graves), and the sim
# side of the same discovery days: TestDiscoveriesRulesGate and
# TestDiscoveriesSurviveSaveAndLoss, whose house stood on day 3
# before and stands on day 1 now, as the cmd pins were renewed;
# and TestLayoutStoresAndHomes, whose first lacks() answer moved
# from the second storehouse to a house, the new priority for a
# village with somebody sleeping outside. The assertions
# themselves are unchanged; only the measured state is renewed.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/homes-renewed-pins.txt"; : > "$R"
go test ./cmd/openemergence -run '^TestDiscoveriesAPI$|^TestDiscoveriesRulesGateAPI$|^TestReactStateCarriesKindAndMind$|^TestYearsState$' -count=1 -v -timeout 10m >"$R" 2>&1 || exit 1
for t in TestDiscoveriesAPI TestDiscoveriesRulesGateAPI TestReactStateCarriesKindAndMind TestYearsState; do
	grep -q "^--- PASS: $t" "$R" || exit 1
done
go test ./internal/sim -run '^TestDiscoveriesRulesGate$|^TestDiscoveriesSurviveSaveAndLoss$|^TestLayoutStoresAndHomes$' -count=1 -v -timeout 10m >>"$R" 2>&1 || exit 1
for t in TestDiscoveriesRulesGate TestDiscoveriesSurviveSaveAndLoss TestLayoutStoresAndHomes; do
	grep -q "^--- PASS: $t" "$R" || exit 1
done
echo "homes-renewed-pins: PASS"
