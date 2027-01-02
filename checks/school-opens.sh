#!/bin/sh
# checks/school-opens.sh — GOAL outcome 1, in full: with the built-in
# brain, default rules, map 64, seeds 1 to 12, 400 days, somebody can
# write by day 200 in at least 10 villages and at least 11 have a school
# that opened by day 250. Loosened from every village (T6, see
# checks/school-writes-by-200.sh). The twelve villages run side by side
# in TestSchoolOutcomes12/outcome1 (about a minute and a half).
set -u
cd "$(dirname "$0")/.." || exit 1
go test ./internal/sim -run '^TestSchoolOutcomes12/outcome1$' -count=1 -v > /tmp/opencode/school-opens-test.log 2>&1 \
	|| { tail -n 30 /tmp/opencode/school-opens-test.log; exit 1; }
grep -q -- '--- PASS: TestSchoolOutcomes12/outcome1' /tmp/opencode/school-opens-test.log || exit 1
echo "school-opens: PASS"
