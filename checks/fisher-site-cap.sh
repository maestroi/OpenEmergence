#!/bin/sh
# Fisher is capped only while a site stands open. Capping it on
# build (site or lack) capped fisher on most days, sped the
# no-plans arm of TestOwnPlansStaysFast but not the plans arm,
# and ./verify.sh failed on that test. TestStubFisherCappedOnlyWhileSiteOpen
# pins the site-only trigger; checks/own-plans-speed.sh pins the speed.
set -e
cd "$(dirname "$0")/.."
R="$(git rev-parse --git-dir)/openloop-evidence/fisher-site-cap.txt"
mkdir -p "$(dirname "$R")"
go test ./internal/llm -run '^TestStubFisherCappedOnlyWhileSiteOpen$' -count=1 -v 2>&1 | tee "$R" | grep -q '^--- PASS: TestStubFisherCappedOnlyWhileSiteOpen'
echo "fisher-site-cap: PASS"
