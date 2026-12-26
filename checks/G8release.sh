#!/bin/sh
# checks/G8release.sh — goal-8 M8: the 0.10.0 release, proven locally.
# PLAN M8: VERSION says 0.10.0, every pin the bump re-recorded in the same
# increment carries 0.10.0, CHANGELOG carries the `## 0.10.0` section (the
# release workflow extracts it verbatim as the release notes), ci.yml runs the
# nature yardstick (`sh checks/G8nature.sh 1 512`) after the goal-7 step, and
# a fresh build's `--version` prints 0.10.0. Nothing here pushes a tag or
# publishes a release (a human act, proven locally only; the suggested tag
# v0.10.0 rides NOTES.md). Headless; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G8release.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/G8release.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

# The manifest of record.
V=$(cat VERSION)
[ "$V" = "0.10.0" ] || die "VERSION says $V, must say 0.10.0 (M8 bumped the manifest)"
ok "VERSION says 0.10.0"

# The pins M8 re-recorded in the same bump: every one carries 0.10.0, so no
# pin still reads 0.9.0.
for f in cmd/openemergence/m7_version_test.go \
	cmd/openemergence/m8b_version_bump_test.go \
	checks/M7.sh checks/G3M8.sh checks/G4M8.sh checks/G5M8.sh \
	checks/G6M10.sh checks/G7release.sh deploy/stack.yml \
	TRY-IT.md README.md; do
	test -f "$f" || die "the version pin file $f is missing"
	grep -q '0\.10\.0' "$f" || die "the version pin $f does not carry 0.10.0 (VERSION is $V)"
done
ok "the eleven pins M8 re-recorded carry 0.10.0"

# The release notes: the section the workflow extracts verbatim.
grep -q '^## 0.10.0' CHANGELOG.md \
	|| die "CHANGELOG lacks the '## 0.10.0' section (the release notes the workflow extracts)"
ok "CHANGELOG carries the '## 0.10.0' section"

# The workflows parse (actionlint is not installed on this box), and ci.yml
# runs the nature yardstick AFTER the goal-7 town step — the line order is
# the claim (GOAL "Done means": CI runs outcomes 1 and 5 on seeds 1 and 512).
python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" \
	.github/workflows/ci.yml .github/workflows/release.yml \
	|| die "the workflows do not parse as YAML"
vy=$(grep -n 'run: ./verify.sh' .github/workflows/ci.yml | head -1 | cut -d: -f1)
ty=$(grep -n 'run: sh checks/G7town.sh 512 650' .github/workflows/ci.yml | head -1 | cut -d: -f1)
ny=$(grep -n 'run: sh checks/G8nature.sh 1 512' .github/workflows/ci.yml | head -1 | cut -d: -f1)
[ -n "$vy" ] && [ -n "$ty" ] && [ -n "$ny" ] || die "ci.yml lacks the verify, G7town or G8nature step"
[ "$vy" -lt "$ty" ] || die "ci.yml runs the G7town step (line $ty) not after ./verify.sh (line $vy)"
[ "$ty" -lt "$ny" ] || die "ci.yml runs the G8nature step (line $ny) not after the goal-7 G7town step (line $ty)"
ok "ci.yml runs 'sh checks/G8nature.sh 1 512' (line $ny) after the goal-7 step (line $ty)"

# The user-facing surface: a fresh build prints the manifest version.
BIN=/tmp/opencode/oe-g8-release
go build -o "$BIN" ./cmd/openemergence || die "the build fails"
got=$("$BIN" --version)
[ "$got" = "0.10.0" ] || die "openemergence --version prints '$got', want 0.10.0"
rm -f "$BIN"
ok "openemergence --version prints 0.10.0"

printf 'G8release.sh: PASS (all checks)\n' | tee -a "$R"