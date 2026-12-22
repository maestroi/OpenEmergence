#!/bin/sh
# checks/donegate.sh — the delivery-plumbing done-gate in one backtick-free
# yardstick (PLAN.md [checks] item, re-filed 2026-12-19; de-duplicated
# 2026-12-22, fix item). The DONE gate re-runs every yardstick on its own,
# so this script runs none itself — it keeps only the surfaces no yardstick
# covers: the M1–M8 syntax ladder (test -f + sh -n, m = 1..8) and the ci.yml
# assertions (YAML parse, push/pull_request/setup-go/verify.sh tokens, no
# `checks/M` reference in ci.yml). First failing assertion fails the script;
# report to $(git rev-parse --git-dir)/openloop-evidence/donegate.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV"
R="$EV/donegate.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
ladder() { # ladder MAX — every goal-2 yardstick M1..MAX exists and parses
	m=1
	while [ "$m" -le "$1" ]; do
		test -f "checks/M$m.sh" || die "checks/M$m.sh missing"
		sh -n "checks/M$m.sh" || die "checks/M$m.sh does not parse"
		m=$((m+1))
	done
}

# 1. M1–M8 syntax ladder (existence + parse; no yardstick is run).
ladder 8
ok "M1–M8 syntax ladder"

# 2. ci.yml: YAML parse + required tokens, no checks/M reference.
python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" \
	.github/workflows/ci.yml >>"$R" 2>&1 || die "ci.yml does not parse as YAML"
grep -q "push" .github/workflows/ci.yml || die "ci.yml lacks push"
grep -q "pull_request" .github/workflows/ci.yml || die "ci.yml lacks pull_request"
grep -q "setup-go" .github/workflows/ci.yml || die "ci.yml lacks setup-go"
grep -q "verify.sh" .github/workflows/ci.yml || die "ci.yml lacks verify.sh"
! grep -q "checks/M" .github/workflows/ci.yml || die "ci.yml references checks/M"
ok "ci.yml: YAML + push/pull_request/setup-go/verify.sh, no checks/M"

printf 'donegate.sh: PASS (all checks)\n' | tee -a "$R"
