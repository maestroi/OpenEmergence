#!/bin/sh
# checks/G6M10.sh — goal-6 M10 yardstick: release and docs local-ready
# (ACCEPTANCE M10 + PLAN §Rulings). VERSION says 0.10.0 with its pins
# re-recorded in the same increment (m7_version_test.go, checks/M7.sh,
# checks/G3M8.sh, checks/G4M8.sh, checks/G5M8.sh); ci.yml carries the
# goal-6 outcome gates (GOAL "Done means": outcomes 1, 2 and 8 and a short
# form of 3 and 4 — outcome 8 rides the repo suites ci.yml already runs);
# the local build prints 0.10.0; the README explains the order of needs and
# `sweep` and shows the sweep table behind the chosen defaults. The release
# itself is a human act — proven locally only, no tag is pushed. Red until
# M10 closes. Headless; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G6M10.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G6M10.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g6m10
W=/tmp/opencode

v=$(cat VERSION)
[ "$v" = "0.10.0" ] || die "VERSION says $v, must say 0.10.0 (ACCEPTANCE M10)"
ok "VERSION says 0.10.0"

for f in cmd/openemergence/m7_version_test.go checks/M7.sh checks/G3M8.sh checks/G4M8.sh checks/G5M8.sh; do
	test -f "$f" || die "the version pin file $f is missing"
	grep -q '0\.10\.0' "$f" || die "the version pin $f was not re-recorded to 0.10.0 (VERSION is $v)"
done
ok "the five version pins carry 0.10.0"

python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" \
	.github/workflows/ci.yml .github/workflows/release.yml \
	|| die "the workflows do not parse as YAML"
grep -q 'verify.sh' .github/workflows/ci.yml || die "ci.yml lacks the verify.sh step"
for t in TestG6SweepMatchesSingleRun TestG6NoStarvedWithFoodInStore TestG6VillageShortForm; do
	grep -q -- "$t" .github/workflows/ci.yml \
		|| die "ci.yml lacks the goal-6 outcome gate $t (GOAL Done means: outcomes 1, 2 and a short 3/4)"
done
ok "ci.yml carries the goal-6 outcome gates (sweep rows, starved-with-food, village short form) beside verify.sh"

go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" --version 2>/dev/null | grep -qxF "$v" || die "the local build does not print $v"
ok "the local build prints $v (--version)"

grep -qi 'sweep' README.md || die "README does not explain sweep (GOAL Done means)"
grep -qiE 'order of needs|what comes first' README.md || die "README does not explain the order of needs (GOAL Done means)"
grep -qE '^\|.*setting.*births' README.md || die "README lacks the sweep table behind the chosen defaults (GOAL Done means)"
# T5 (2026-12-24 goal change): the README says plainly the scope the default
# rules were measured on — seeds 1-10, 30 game days, nothing beyond.
grep -qiE 'measured on seeds 1-10 for 30 game days' README.md \
	|| die "README lacks the measurement-scope sentence (seeds 1-10, 30 game days — not longer, not other maps; T5)"
grep -qiE 'not longer' README.md || die "the scope sentence does not say the measurement stops at 30 game days (T5)"
ok "README explains the order of needs and sweep and shows its table"

printf 'G6M10.sh: PASS (all checks)\n' | tee -a "$R"
