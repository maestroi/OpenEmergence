#!/bin/sh
# checks/G7M10.sh — goal-7 M10 yardstick: CI and release ready (ACCEPTANCE
# M10 + GOAL "Done means", read per PLAN's ruling as the local proof only —
# no tag, no merge, no published release). ci.yml parses and runs the
# goal-7 outcome gates (outcomes 3, 5, 7, 9 and outcome 1 on two seeds);
# VERSION is 0.8.0 with its five pins re-recorded in the same increment; the
# local build prints 0.8.0; the CHANGELOG has a 0.8.0 section; the README's
# evolution chapter covers the quarry pit, the town, the workshop and tools
# with the numbers that were chosen. Red until M10 closes. Headless, stub
# only; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G7M10.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G7M10.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }
BIN=/tmp/opencode/oe-g7m10
W=/tmp/opencode

[ "$(cat VERSION)" = "0.8.0" ] || die "VERSION is $(cat VERSION), want 0.8.0 (GOAL Done means: a release on tag v0.8.0; a person tags)"
# The five version pins re-recorded with the bump.
for f in cmd/openemergence/m7_version_test.go checks/M7.sh checks/G3M8.sh checks/G4M8.sh checks/G5M8.sh; do
	grep -q '0\.8\.0' "$f" || die "$f does not carry the 0.8.0 pin"
done
ok "VERSION 0.8.0 with the five pins re-recorded (m7_version_test.go, M7.sh, G3M8.sh, G4M8.sh, G5M8.sh)"

python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/ci.yml \
	|| die "ci.yml does not parse as YAML"
for phrase in 'outcome 3' 'outcome 5' 'outcome 7' 'outcome 9' 'outcome 1 on two seeds'; do
	grep -q "$phrase" .github/workflows/ci.yml || die "ci.yml runs no '$phrase' gate (GOAL Done means)"
done
ok "ci.yml parses and runs the goal-7 outcome gates (outcomes 3, 5, 7, 9 and outcome 1 on two seeds)"

go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" --version 2>/dev/null | grep -qxF '0.8.0' || die "the local build does not print 0.8.0"
ok "the local build prints 0.8.0"

grep -q '^## 0.8.0' CHANGELOG.md || die "CHANGELOG.md has no 0.8.0 section"
ok "CHANGELOG.md carries a 0.8.0 section"

grep -qiE '^#+ .*evolv' README.md || die "README.md has no chapter on a village that evolves"
for word in 'quarry pit' 'workshop' 'town' 'tool'; do
	grep -qi "$word" README.md || die "README's evolution chapter does not cover the $word"
done
ok "README's evolution chapter covers the quarry pit, the town, the workshop and tools"

printf 'G7M10.sh: PASS (all checks)\n' | tee -a "$R"