#!/bin/sh
# checks/school-discovery.sh — the school is a discovery: finishing a
# school in a prepared town finds it on that day, and the finding stays
# found after the school burns down, after the rule goes off, and
# through a save and load; before the finish there is only the hint.
set -u
cd "$(dirname "$0")/.." || exit 1
mkdir -p /tmp/opencode
go test ./internal/sim -run '^TestSchoolDiscovery$' -count=1 -v > /tmp/opencode/school-discovery.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-discovery.log; exit 1; }
grep -q '^--- PASS: TestSchoolDiscovery' /tmp/opencode/school-discovery.log || exit 1
echo "school-discovery: PASS"
