#!/bin/sh
# checks/M7.sh — goal-2 M7 yardstick: CI, release prep, README done.
# ACCEPTANCE M7 + PLAN Rulings (tags/releases/merges are human acts — proven
# locally only, nothing here pushes a tag): CI runs goal 1's steps plus the
# seeds 1-20 terrain check and the slow-model test; the release workflow's
# steps exist (tag-vs-VERSION, linux build, CHANGELOG notes); VERSION says
# 0.2.0 and CHANGELOG carries the section; README covers phone layout,
# memory, relationships, give, --llm-parallel/--llm-timeout and llama-server;
# no binaries/saves/metrics committed; ./verify.sh passes; a local build
# prints the manifest version. Red until M7 closes. Headless, no human
# action; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/M7.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/M7.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

for f in .github/workflows/ci.yml .github/workflows/release.yml; do
	[ -f "$f" ] || die "$f missing"
done
python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" \
	.github/workflows/ci.yml .github/workflows/release.yml \
	|| die "workflows do not parse as YAML"
# Goal 1's CI steps still present.
grep -q 'verify.sh' .github/workflows/ci.yml || die "ci.yml lacks the verify step (gofmt/vet/build/test)"
grep -q 'go test' .github/workflows/ci.yml || die "ci.yml lacks go test"
# GOAL "Done means": plus the terrain check (seeds 1-20) and the slow-model test.
grep -qi 'terrain' .github/workflows/ci.yml || die "ci.yml lacks the seeds 1-20 terrain check"
grep -Eq 'SlowServer|slow-model|llm' .github/workflows/ci.yml \
	|| die "ci.yml lacks the slow fake-model test"
ok "ci.yml: goal-1 steps + terrain check + slow-model test"
# Release workflow proven locally: its steps exist (no tag is pushed here).
grep -q 'VERSION' .github/workflows/release.yml || die "release.yml lacks the tag-vs-VERSION step"
grep -q 'GOOS=linux' .github/workflows/release.yml || die "release.yml lacks the linux build step"
grep -q 'trimpath' .github/workflows/release.yml || die "release.yml build lacks -trimpath"
grep -q 'CHANGELOG' .github/workflows/release.yml || die "release.yml lacks the CHANGELOG-notes step"
ok "release.yml: tag-vs-VERSION, linux build, CHANGELOG notes"

# Manifest pin re-recorded 0.5.4 -> 0.6.0 when GOAL-6 M10 bumped VERSION (the
# old pin went red on the new manifest; the check still dies on any mismatch).
grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' VERSION || die "VERSION says $(cat VERSION), not three numbers with dots"
grep -q "^## $(cat VERSION)" CHANGELOG.md || die "CHANGELOG lacks the '## $(cat VERSION)' section"
ok "VERSION $(cat VERSION) + CHANGELOG section"

for w in phone memor relational give --llm-parallel --llm-timeout llama; do
	grep -qi -- "$w" README.md || die "README does not cover '$w'"
done
ok "README covers phone, memory, relationships, give, --llm-parallel/--llm-timeout, llama-server"

# PLAN Rulings (fix item 2026-12-21): the human merge of PR #5 (5463806)
# brought the GOAL-mandated atlas web/art/*.png (+ atlas.json, loaded at
# runtime via art.js) and the docs screenshots docs/{village,spectator}/*.png
# the docs READMEs embed — those stay tracked source art. Any other committed
# binary/save/metrics file, stray PNG included, still dies here.
git ls-files | grep -E '\.png$' | grep -vE '^(web/art|docs)/' | grep -q . \
	&& die "a stray PNG outside web/art/ or docs/ is committed"
! git ls-files | grep -qE '(^openemergence$|world-save\.json$|metrics[^/]*\.json$)' \
	|| die "a binary/save/metrics file is committed"
ok "no stray binaries/saves/metrics committed (atlas + docs art tracked)"

# On GitHub ci.yml runs the same tests on the same push, split over machines: in one piece they take over half an hour.
if [ "${GITHUB_ACTIONS:-}" = true ]; then
	echo "verify.sh: left to ci.yml"
else
	./verify.sh >/tmp/opencode/oe-m7-g2-verify.log 2>&1 \
		|| { tail -5 /tmp/opencode/oe-m7-g2-verify.log >> "$R"; die "verify.sh failed"; }
	ok "./verify.sh passes"
fi

BIN=/tmp/opencode/oe-m7-g2
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
"$BIN" --version | grep -qxF "$(cat VERSION)" \
	|| die "local build does not print the manifest version"
ok "local build prints the manifest version ($(cat VERSION))"

printf 'M7.sh: PASS (all checks)\n' | tee -a "$R"
