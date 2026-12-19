#!/bin/sh
# checks/M8.sh — goal-2 M8 yardstick: delivery plumbing (CI, Docker, docs).
# Revived by the done-gate regression (PLAN.md): the gate entries
# "plan M8 CI, Docker and docs" (`sh checks/M8.sh`) and the [checks] rung
# (`test -f checks/M8.sh`) require this file to exist and pass, so the
# layout that retired it (PLAN Rulings: goal 1 archived) is changed here —
# NOTES.md records which. It encodes goal 1's M8 acceptance headlessly for
# goal 2's tree: a Dockerfile that builds and runs `openemergence serve`
# (docker daemon unavailable on this box — LESSONS: prove the build stage by
# running its command on a fresh clone), ci.yml on push + pull_request with
# setup-go + verify.sh and the GOAL "Done means" terrain + slow-model steps
# (NOTES.md, 2026-12-19: the delivery-plumbing gate entry forbids `checks/M`
# in ci.yml, so CI invokes those tests directly), README covering how to run, the page
# controls, llama-server, the headless commands and the rules, a TRY-IT.md
# quickstart, and `git status` clean after the run. Every assertion compares
# against GOAL.md/ACCEPTANCE.md reference values, never this program's own
# output. Artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/M8.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"
mkdir -p "$EV" /tmp/opencode
R="$EV/M8.txt"
: > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

# Dockerfile (goal 1 M8: "a Dockerfile builds and runs `openemergence serve`").
[ -f Dockerfile ] || die "Dockerfile missing"
grep -q '^FROM golang:.* AS build' Dockerfile || die "Dockerfile lacks the build stage"
grep -q '^FROM alpine' Dockerfile || die "Dockerfile lacks the runtime stage"
grep -q 'CGO_ENABLED=0 go build -trimpath' Dockerfile \
	|| die "Dockerfile build lacks CGO_ENABLED=0/-trimpath (static binary)"
grep -q '^ENTRYPOINT \["openemergence"\]' Dockerfile || die "Dockerfile ENTRYPOINT is not openemergence"
grep -q '^CMD \["serve"\]' Dockerfile || die "Dockerfile CMD is not serve"
grep -q '^EXPOSE 8080' Dockerfile || die "Dockerfile lacks EXPOSE 8080"
ok "Dockerfile: two stages, static -trimpath build, ENTRYPOINT openemergence + CMD serve, EXPOSE 8080"

# The Dockerfile's build stage, reproduced on a fresh clone (no daemon):
# the binary it yields must print the manifest version.
rm -rf /tmp/opencode/oe-m8-docker
git clone -q . /tmp/opencode/oe-m8-docker || die "git clone of the repo failed"
BIN=/tmp/opencode/oe-m8-docker/openemergence-m8
( cd /tmp/opencode/oe-m8-docker && CGO_ENABLED=0 go build -trimpath -o "$BIN" ./cmd/openemergence ) \
	|| die "the Dockerfile's build command fails on a fresh clone"
"$BIN" --version | grep -qxF "$(cat VERSION)" \
	|| die "the clone build does not print the manifest version ($(cat VERSION))"
ok "Dockerfile build stage reproduces on a fresh clone; --version = $(cat VERSION)"

# CI plumbing (goal 1 [devops]: ci.yml on push + pull_request; GOAL "Done
# means": the terrain check and the slow fake model test are in CI).
for f in .github/workflows/ci.yml .github/workflows/release.yml; do
	[ -f "$f" ] || die "$f missing"
done
python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" \
	.github/workflows/ci.yml .github/workflows/release.yml \
	|| die "workflows do not parse as YAML"
grep -q 'push' .github/workflows/ci.yml || die "ci.yml lacks push"
grep -q 'pull_request' .github/workflows/ci.yml || die "ci.yml lacks pull_request"
grep -q 'setup-go' .github/workflows/ci.yml || die "ci.yml lacks setup-go"
grep -q 'verify.sh' .github/workflows/ci.yml || die "ci.yml lacks the verify step"
# GOAL "Done means": the terrain check (seeds 1-20) and the slow fake model
# test are in CI — invoked directly (the delivery-plumbing gate entry forbids
# `checks/M` in ci.yml; NOTES.md records the layout change).
grep -qi 'terrain' .github/workflows/ci.yml || die "ci.yml lacks the terrain check"
grep -Eq 'SlowServer|slow-model|llm' .github/workflows/ci.yml \
	|| die "ci.yml lacks the slow fake-model test"
ok "ci.yml: push+PR, setup-go, verify.sh, terrain + slow-model steps; release.yml parses"

# Docs (goal 1 M8: README documents how to run it, the page's controls,
# pointing at llama-server, the headless commands and the game rules, plus
# a TRY-IT.md quickstart).
for w in "openemergence serve" "openemergence run" "openemergence replay" \
	 Pause Rain Save llama rules; do
	grep -q -- "$w" README.md || die "README does not cover '$w'"
done
[ -s TRY-IT.md ] || die "TRY-IT.md missing"
grep -Eq '^[0-9]+\.' TRY-IT.md || die "TRY-IT.md has no numbered steps"
ok "README: run/controls/llama/rules; TRY-IT.md numbered quickstart"

# Goal 1 M8: "git status stays clean after runs" (artifacts above are in /tmp).
[ -z "$(git status --porcelain)" ] || { git status --porcelain >> "$R"; die "tree not clean after the run"; }
ok "git status clean after the run"

printf 'M8.sh: PASS (all checks)\n' | tee -a "$R"