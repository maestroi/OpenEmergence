#!/bin/sh
# checks/school-costs.sh — GOAL outcome 5: the village can afford it.
# With the rule on, the twelve villages of
# TestSchoolOutcomes12/outcome5 have at least 95% of the people they
# have with it off, counted together over days 200, 300 and 400, and
# at most 5 more people starve in all twelve together.
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestSchoolOutcomes12/outcome5$' -count=1 -v > /tmp/opencode/school-costs-test.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-costs-test.log; exit 1; }
grep -q -- '--- PASS: TestSchoolOutcomes12/outcome5' /tmp/opencode/school-costs-test.log || exit 1
echo "school-costs: PASS"
