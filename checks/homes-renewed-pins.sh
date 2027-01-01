#!/bin/sh
# checks/homes-renewed-pins.sh — the cmd exact-state pins that family
# housing moved: TestDiscoveriesAPI and TestDiscoveriesRulesGateAPI
# (discovery days), TestReactStateCarriesKindAndMind (the tick a birth
# reaction is in flight) and TestYearsState (the short-lives seed whose
# day 33 still holds old people, children and graves). The assertions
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
echo "homes-renewed-pins: PASS"
