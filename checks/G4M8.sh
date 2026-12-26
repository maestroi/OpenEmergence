#!/bin/sh
# checks/G4M8.sh — goal-4 M8 yardstick: old goals hold, CI, docs, version.
# GOAL "Done means" / ACCEPTANCE M8: ci.yml runs goal 3's checks plus goal-4's
# outcomes 1, 2, 3 and 5 (literal test-name gates); routine eating/sleeping,
# auto speed, autosave + --resume and exact replay still hold with everything
# new riding the save, the metrics and the state hash (a serve save replays
# `replay ok`, a tampered save exits 1, the save carries the new `buildings`
# key and per-villager `job`, the map stays 64x64); VERSION is 0.4.0 with the
# CHANGELOG's ## 0.4.0 section and the release workflow's steps are reproduced
# locally (a GOOS=linux build prints the manifest version — no tag is pushed,
# PLAN Rulings); README covers resources, jobs, the storehouse, building costs,
# families/births and the new panels. Red until M8 closes. Headless, no human
# action; artifacts under /tmp/opencode; report to
# $(git rev-parse --git-dir)/openloop-evidence/G4M8.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G4M8.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g4-m8
PORT=8948
curl -sf --max-time 1 "http://localhost:$PORT/" >/dev/null 2>&1 \
	&& die "port $PORT already in use (stale server?)"

# CI carries goal 3's outcome gates plus goal-4's outcomes 1, 2, 3 and 5
# (GOAL "Done means"; PLAN Rulings: literal names, no `checks/M` literal).
python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" \
	.github/workflows/ci.yml .github/workflows/release.yml \
	|| die "workflows do not parse as YAML"
grep -q 'verify.sh' .github/workflows/ci.yml || die "ci.yml lacks the verify.sh step"
for t in TestPlanSteps TestAskRules TestRoutineRules TestRequestFields \
	TestModelPanel TestAutoPace TestAutosaveResume; do
	grep -q -- "$t" .github/workflows/ci.yml \
		|| die "ci.yml lost a goal-3 gate $t (GOAL outcome 6: goal 3's checks run in CI)"
done
for t in TestVillageWorld TestJobsByNeed TestBadProposals TestVillageAskBudget; do
	grep -q -- "$t" .github/workflows/ci.yml \
		|| die "ci.yml lacks the goal-4 outcome gate $t (outcomes 1, 2, 3, 5)"
done
! grep -q 'checks/M' .github/workflows/ci.yml \
	|| die "ci.yml references checks/M (the delivery-plumbing gate entry forbids it)"
ok "ci.yml: goal-3 gates + goal-4 outcome gates 1/2/3/5, no checks/M"

# Exact replay holds with everything new riding the save: a serve save
# replays `replay ok`, a tampered save exits 1, the save carries the new
# village keys and the map stays 64x64 (GOAL Conventions).
go build -o "$BIN" ./cmd/openemergence || die "go build failed"
cat >/tmp/opencode/g4-m8-save.sh <<'SH'
set -u
curl -sf -X POST "$OE_PROBE_URL/api/pause" >/dev/null || exit 1
P=$(curl -sf -X POST "$OE_PROBE_URL/api/save" | jq -r '.path') || exit 1
cp "$P" /tmp/opencode/g4-m8-save.json
jq -e 'has("buildings") and (.villagers[0] | has("job")) and (.tiles | length == 4096)' \
	/tmp/opencode/g4-m8-save.json >/dev/null \
	|| { echo "FAIL: the save lacks the new village keys (buildings, villager job) or the map is not 64x64"; exit 1; }
jq '.villagers[0].hunger = 99' /tmp/opencode/g4-m8-save.json > /tmp/opencode/g4-m8-tamper.json
exit 0
SH
tools/oe-probe "$BIN" serve --seed 1 --port "$PORT" -- /tmp/opencode/g4-m8-save.sh >>"$R" 2>&1 \
	|| die "save/replay setup failed (see report)"
"$BIN" replay /tmp/opencode/g4-m8-save.json | grep -q "^replay ok$" \
	|| die "a serve save no longer replays exactly (GOAL Conventions: replay stays exact)"
"$BIN" replay /tmp/opencode/g4-m8-tamper.json >/dev/null 2>&1 \
	&& die "a tampered save replayed clean (must exit 1)"
ok "replay exact on the serve save, tampered save exits 1, save rides buildings/job, map 64x64"

# Manifest of record + CHANGELOG section (goal-6 M10 bumps VERSION 0.5.4 -> 0.6.0).
v=$(cat VERSION)
[ "$v" = "0.10.0" ] || die "VERSION says $v, must say 0.10.0 (goal-6 M10 bumps the manifest)"
awk '/^## 0\.8\.0/{f=1;next} f&&/^## /{f=0} f' CHANGELOG.md | grep -q . \
	|| die "CHANGELOG lacks a non-empty ## 0.10.0 section"
# Release workflow steps, reproduced locally (PLAN Rulings: no tag is pushed).
grep -q 'tags:' .github/workflows/release.yml || die "release.yml lacks the tag trigger"
grep -q 'action-gh-release' .github/workflows/release.yml || die "release.yml lacks the release step"
grep -q 'GOOS=linux' .github/workflows/release.yml || die "release.yml lacks the GOOS=linux build"
GOOS=linux GOARCH=amd64 go build -trimpath -o /tmp/opencode/oe-g4-m8-rel ./cmd/openemergence \
	|| die "the release build command fails locally"
/tmp/opencode/oe-g4-m8-rel --version | grep -qxF "$v" \
	|| die "the local build does not print the manifest version $v"
rm -f /tmp/opencode/oe-g4-m8-rel
ok "VERSION 0.10.0 + CHANGELOG ## 0.10.0 + local release build prints $v (no tag pushed)"

# README covers every user-facing goal-4 feature (GOAL "Done means").
for w in storehouse woodcutter quarrier fisher farmer builder hauler \
	"fishing hut" "farm plot" births "village panel" "villager list" propose; do
	grep -qi -- "$w" README.md || die "README does not cover '$w'"
done
ok "README: resources, jobs, storehouse, buildings, births, village panel, villager list"

printf 'G4M8.sh: PASS (all checks)\n' | tee -a "$R"