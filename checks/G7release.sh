#!/bin/sh
# checks/G7release.sh — goal-7 M8c: the 0.10.0 release, proven locally.
# PLAN M8c on M8a/M8b: VERSION says 0.10.0, the nine pins M8b re-recorded in
# the same bump carry 0.10.0, CHANGELOG carries the `## 0.10.0` section (the
# release workflow extracts it verbatim as the release notes), and ci.yml runs
# the town yardstick (`sh checks/G7town.sh 512 650`) after `./verify.sh`.
# Nothing here pushes a tag or publishes a release (PLAN Rulings: the release
# is a human act, proven locally only; the suggested tag v0.10.0 rides
# NOTES.md). Headless, no human action; artifacts under /tmp/opencode; report
# to $(git rev-parse --git-dir)/openloop-evidence/G7release.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/G7release.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

# The manifest of record.
V=$(cat VERSION)
[ "$V" = "0.10.0" ] || die "VERSION says $V, must say 0.10.0 (M8b bumped the manifest)"
ok "VERSION says 0.10.0"

# The pins M8b re-recorded in the same bump (PLAN M8b's list): every one
# carries 0.10.0, so no pin still reads 0.8.0.
for f in cmd/openemergence/m7_version_test.go checks/M7.sh checks/G3M8.sh \
	checks/G4M8.sh checks/G5M8.sh checks/G6M10.sh deploy/stack.yml \
	TRY-IT.md README.md; do
	test -f "$f" || die "the version pin file $f is missing"
	grep -q '0\.10\.0' "$f" || die "the version pin $f does not carry 0.10.0 (VERSION is $V)"
done
ok "the nine pins M8b re-recorded carry 0.10.0"

# The release notes: the section the workflow extracts verbatim.
grep -q '^## 0.10.0' CHANGELOG.md \
	|| die "CHANGELOG lacks the '## 0.10.0' section (the release notes the workflow extracts)"
ok "CHANGELOG carries the '## 0.10.0' section"

# The workflows parse (actionlint is not installed on this box), and ci.yml
# runs the town yardstick AFTER ./verify.sh — the line order is the claim;
# a town step before the verify step would not be "after" it.
python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" \
	.github/workflows/ci.yml .github/workflows/release.yml \
	|| die "the workflows do not parse as YAML"
vy=$(grep -n 'run: ./verify.sh' .github/workflows/ci.yml | head -1 | cut -d: -f1)
ty=$(grep -n 'run: sh checks/G7town.sh 512 650' .github/workflows/ci.yml | head -1 | cut -d: -f1)
[ -n "$vy" ] && [ -n "$ty" ] || die "ci.yml lacks the verify or the G7town step"
[ "$vy" -lt "$ty" ] || die "ci.yml runs the G7town step (line $ty) not after ./verify.sh (line $vy)"
ok "ci.yml runs 'sh checks/G7town.sh 512 650' (line $ty) after ./verify.sh (line $vy)"

printf 'G7release.sh: PASS (all checks)\n' | tee -a "$R"