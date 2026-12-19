#!/bin/sh
# checks/donegate.sh — the delivery-plumbing done-gate in one backtick-free
# yardstick (PLAN.md [checks] item, re-filed 2026-12-19). The loop's DONE
# claim runs the gate as five shell commands; the re-filed item's gate command
# died in the loop's shell at the first inner backtick (NOTES.md), so this
# script re-runs the same set in one file, first failing assertion failing it:
#   1. `sh checks/M1.sh`
#   2. the M1–M8 syntax-then-run ladder (`test -f checks/M$m.sh &&
#      sh -n checks/M$m.sh` for m = 1..8), then `sh checks/M1.sh`
#   3. `sh checks/M8.sh`
#   4. the M1–M7 syntax ladder, then `sh checks/M1.sh && sh checks/M2.sh` —
#      the old `[checks] rewrite` entry's `! sh checks/M2.sh` demand (written
#      when M2 was still open) is retired in CHECKS.md, "superseded by M2
#      yardstick script … holds only while the M2 yardstick passes"; M2 passes
#      on the current tree and GOAL.md "Success looks like" 2 requires the
#      phone layout to work, so the rung runs M2 green (NOTES.md records the
#      contradiction and the resolution)
#   5. ci.yml parsed as YAML carrying push, pull_request, setup-go and
#      verify.sh, with no `checks/M` reference in it
# Nothing weakened: same yardstick scripts and ci.yml as the gate's set.
# Headless, no human action; report to
# $(git rev-parse --git-dir)/openloop-evidence/donegate.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV"
R="$EV/donegate.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
ladder() { # ladder MAX — every checks/M1..MAX.sh exists and parses
	m=1
	while [ "$m" -le "$1" ]; do
		test -f "checks/M$m.sh" || die "checks/M$m.sh missing"
		sh -n "checks/M$m.sh" || die "checks/M$m.sh does not parse"
		m=$((m+1))
	done
}

# 1. M1 yardstick (real PixiJS village, census).
sh checks/M1.sh >>"$R" 2>&1 || die "checks/M1.sh failed (report: $R)"
ok "sh checks/M1.sh"

# 2. M1–M8 syntax-then-run ladder, then M1 again.
ladder 8
sh checks/M1.sh >>"$R" 2>&1 || die "checks/M1.sh failed after the M1–M8 ladder"
ok "M1–M8 syntax ladder + sh checks/M1.sh"

# 3. M8 yardstick (delivery plumbing).
sh checks/M8.sh >>"$R" 2>&1 || die "checks/M8.sh failed (report: $R)"
ok "sh checks/M8.sh"

# 4. M1–M7 syntax ladder, then M1 and M2 (M2 green per the CHECKS.md
# retirement of the `! sh checks/M2.sh` demand).
ladder 7
sh checks/M1.sh >>"$R" 2>&1 || die "checks/M1.sh failed after the M1–M7 ladder"
sh checks/M2.sh >>"$R" 2>&1 || die "checks/M2.sh failed (report: $R)"
ok "M1–M7 syntax ladder + sh checks/M1.sh && sh checks/M2.sh"

# 5. ci.yml: YAML parse + required tokens, no checks/M reference.
python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" \
	.github/workflows/ci.yml >>"$R" 2>&1 || die "ci.yml does not parse as YAML"
grep -q "push" .github/workflows/ci.yml || die "ci.yml lacks push"
grep -q "pull_request" .github/workflows/ci.yml || die "ci.yml lacks pull_request"
grep -q "setup-go" .github/workflows/ci.yml || die "ci.yml lacks setup-go"
grep -q "verify.sh" .github/workflows/ci.yml || die "ci.yml lacks verify.sh"
! grep -q "checks/M" .github/workflows/ci.yml || die "ci.yml references checks/M"
ok "ci.yml: YAML + push/pull_request/setup-go/verify.sh, no checks/M"

printf 'donegate.sh: PASS (all checks)\n' | tee -a "$R"
