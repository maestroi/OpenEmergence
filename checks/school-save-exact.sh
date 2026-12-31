#!/bin/sh
# checks/school-save-exact.sh — GOAL outcome 8, the school half, kept
# cheap: a save taken at a mixed home-and-school mid-morning must go on
# exactly for 200 days in the loaded world. The probe this replaces
# marshaled both worlds' full-history save documents on every tick,
# which is quadratic in the history and timed verify.sh out (it was
# still running at 220 s); TestSchoolSaveStaysExact200Days compares
# StateHash per tick and the full document once a day instead. The
# 180 s bound below fails the check if the comparison ever grows back
# into the quadratic shape.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV"
R="$EV/school-save-exact.txt"; : > "$R"
timeout 180 go test ./internal/sim -run '^TestSchoolSaveStaysExact200Days$' -count=1 -timeout 170s -v 2>&1 | tee -a "$R" | grep -q '^--- PASS: TestSchoolSaveStaysExact200Days' || exit 1
echo "school-save-exact: PASS"
