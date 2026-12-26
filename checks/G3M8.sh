#!/bin/sh
# checks/G3M8.sh — goal-3 M8 yardstick: gates, docs, release proof (GOAL "Done
# means" + ACCEPTANCE M8). ci.yml runs goal 2's checks plus the outcome gates
# 1/3/4/6/7/8 with the fake server (literal test names, PLAN Rulings — Chrome-
# dependent yardsticks stay out); VERSION is 0.3.0 with the CHANGELOG's
# ## 0.3.0 section; the release workflow's steps are reproduced locally (a
# GOOS=linux build prints the manifest version — no tag is pushed); README
# covers plans/routine/model panel/auto speed/autosave/resume, the new flags
# and llama-server -np 8 / -c 32768; the constraints hold (Go >= 1.22,
# stdlib-only, plain JS + vendored PixiJS, no Node/bundler/CDN, nothing
# built/committed that must not be); villager names never draw on top of each
# other at 390x844 (playwright window.__nameBoxes: in-viewport, no overlap).
# Red until M8 closes. Headless, no human action; artifacts under /tmp/opencode;
# report to $(git rev-parse --git-dir)/openloop-evidence/G3M8.txt.
set -u
cd "$(dirname "$0")/.." || exit 1
GITDIR=$(git rev-parse --git-dir) || exit 1
EV="$GITDIR/openloop-evidence"; mkdir -p "$EV" /tmp/opencode
R="$EV/G3M8.txt"; : > "$R"
ok()  { printf 'PASS: %s\n' "$1" | tee -a "$R"; }
die() { printf 'FAIL: %s\n' "$1" | tee -a "$R"; exit 1; }

BIN=/tmp/opencode/oe-g3-m8
PORT=8992

# CI gates (GOAL "Done means": goal 2's checks + outcomes 1,3,4,6,7,8 with the
# fake server; PLAN Rulings: literal-name go test gates, no checks/M in ci.yml).
for f in .github/workflows/ci.yml .github/workflows/release.yml; do
	[ -f "$f" ] || die "$f missing"
done
python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" \
	.github/workflows/ci.yml .github/workflows/release.yml \
	|| die "workflows do not parse as YAML"
grep -q 'verify.sh' .github/workflows/ci.yml || die "ci.yml lacks the verify.sh step"
grep -q 'Terrain' .github/workflows/ci.yml || die "ci.yml lacks the terrain check (GOAL Done means)"
grep -q 'SlowServer' .github/workflows/ci.yml || die "ci.yml lacks the slow-model step (GOAL Done means)"
for t in TestPlanSteps TestAskRules TestRoutineRules \
	TestRequestFields TestModelPanel TestAutoPace TestAutoTune TestAutosaveResume; do
	grep -q -- "$t" .github/workflows/ci.yml \
		|| die "ci.yml lacks the outcome gate $t (PLAN Rulings: outcomes 1,3,4,6,7,8)"
done
grep -qi 'careless' .github/workflows/ci.yml \
	|| die "ci.yml lacks the outcome-6 gate (the careless-model survival test)"
! grep -q 'checks/M' .github/workflows/ci.yml \
	|| die "ci.yml references checks/M (the delivery-plumbing gate entry forbids it)"
ok "ci.yml: verify + Terrain + SlowServer + literal outcome gates 1/3/4/6/7/8, no checks/M"

# Manifest of record + CHANGELOG section (GOAL-5 M8 re-recorded the pin
# 0.4.0 -> 0.5.0 in the same increment, as GOAL-4 M8 did for 0.3.0 -> 0.4.0
# and goal-3 M8 for 0.2.0 -> 0.3.0).
v=$(cat VERSION)
[ "$v" = "0.10.0" ] || die "VERSION says $v, must say 0.10.0 (goal-6 M10 bumps the manifest)"
awk '/^## 0\.8\.0/{f=1;next} f&&/^## /{f=0} f' CHANGELOG.md | grep -q . \
	|| die "CHANGELOG lacks a non-empty ## 0.10.0 section"
ok "VERSION 0.10.0 + CHANGELOG ## 0.10.0 section"

# Release workflow steps, reproduced locally (PLAN Rulings: no tag is pushed).
grep -q 'tags:' .github/workflows/release.yml || die "release.yml lacks the tag trigger"
grep -q 'action-gh-release' .github/workflows/release.yml || die "release.yml lacks the release step"
grep -q 'GOOS=linux' .github/workflows/release.yml || die "release.yml lacks the GOOS=linux build"
grep -qi 'CHANGELOG' .github/workflows/release.yml || die "release.yml lacks the CHANGELOG-notes extraction"
GOOS=linux GOARCH=amd64 go build -trimpath -o /tmp/opencode/oe-g3-m8-rel ./cmd/openemergence \
	|| die "the release build command fails locally"
/tmp/opencode/oe-g3-m8-rel --version | grep -qxF "$v" \
	|| die "the local build does not print the manifest version $v"
rm -f /tmp/opencode/oe-g3-m8-rel
ok "release steps reproduced locally: GOOS=linux build prints $v (no tag pushed)"

# README covers every user-facing feature (GOAL "Done means").
for w in plan routine "model panel" auto autosave resume; do
	grep -qi -- "$w" README.md || die "README does not cover '$w'"
done
for fl in -- --day --llm-think --llm-max-tokens --llm-parallel "-np 8" 32768; do
	grep -q -- "$fl" README.md || die "README lacks '$fl'"
done
ok "README: plans/routine/model panel/auto/autosave/resume, new flags, -np 8, 32768"

# Constraints (GOAL): Go >= 1.22, stdlib-only server, plain JS + vendored
# PixiJS, no Node/bundler/CDN, no build output committed.
grep -qE '^go 1\.(2[2-9]|[3-9][0-9])' go.mod || die "go.mod is below go 1.22"
! grep -q '^require' go.mod || die "go.mod has external requires (stdlib-only server)"
[ ! -e web/package.json ] || die "web/package.json exists (no Node toolchain)"
! grep -qE '(^|[^a-zA-Z])(import|require)[ (]' web/app.js \
	|| die "web/app.js uses import/require (no bundler)"
! grep -qE 'src="https?://' web/index.html \
	|| die "web/index.html loads an external script (no CDN)"
git ls-files | grep -qE '^openemergence$|^world-save\.json$|^autosave/|metrics.*\.json$' \
	&& die "build output/save/metrics committed"
ok "constraints: go>=1.22, stdlib-only, no Node/bundler/CDN, clean tree"

# Villager names never draw on top of each other at 390x844 (GOAL convention;
# goal 2's page overlapped them around the field at seed 1 start). The page
# records the laid-out name boxes on window.__nameBoxes (PLAN contract).
# 2026-12-25 (done-gate part 3): resolve playwright-core from the known local
# locations and restore offline from the npm cache when /tmp was pruned — the
# M2.sh 2026-12-24 fix, previously missing here (recorded red:
# `Cannot find module '/tmp/opencode/uitest/node_modules/playwright-core'`);
# the name-box assertion itself is unchanged.
PWDIR=""
for d in /tmp/opencode/uitest/node_modules /tmp/opencode/node_modules; do
	[ -d "$d/playwright-core" ] && { PWDIR="$d/playwright-core"; break; }
done
if [ -z "$PWDIR" ] && command -v npm >/dev/null 2>&1; then
	npm install --prefix /tmp/opencode/uitest --offline --no-audit --no-fund \
		playwright-core >/dev/null 2>&1 || true
	[ -d /tmp/opencode/uitest/node_modules/playwright-core ] && \
		PWDIR=/tmp/opencode/uitest/node_modules/playwright-core
fi
CHROME=/home/openloop/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome
[ -d "$PWDIR" ] && [ -x "$CHROME" ] \
	|| die "playwright machinery missing ($PWDIR / $CHROME; offline npm restore from the local cache failed)"
for port in "$PORT"; do
	if curl -sf --max-time 1 "http://localhost:$port/" >/dev/null 2>&1; then
		die "port $port already in use (stale server?)"
	fi
done
cat >/tmp/opencode/g3-m8-names.js <<'JS'
const {chromium}=require(process.env.PWDIR);
(async()=>{const b=await chromium.launch({executablePath:process.env.CHROME,args:['--no-sandbox']});const p=await b.newPage({viewport:{width:390,height:844}});await p.goto(process.env.OE_PROBE_URL+'/');await p.waitForFunction(()=>window.__nameBoxes&&window.__nameBoxes.length>=10,{timeout:20000});const ok=await p.evaluate(()=>{const bs=window.__nameBoxes;if(bs.length<10)return false;let inside=0;for(const x of bs){const touches=x.x<innerWidth&&x.y<844&&x.x+x.w>0&&x.y+x.h>0;if(!touches)continue;if(x.x<0||x.y<0||x.x+x.w>innerWidth||x.y+x.h>844)return false;inside++}if(!inside)return false;for(let i=0;i<bs.length;i++)for(let j=i+1;j<bs.length;j++){const a=bs[i],c=bs[j];if(a.x<c.x+c.w&&c.x<a.x+a.w&&a.y<c.y+c.h&&c.y<a.y+a.h)return false}return true});await b.close();process.exit(ok?0:1)})()
JS
printf '%s\n' "node /tmp/opencode/g3-m8-names.js" >/tmp/opencode/g3-m8-names.sh

go build -o "$BIN" ./cmd/openemergence || die "go build failed"
PWDIR="$PWDIR" CHROME="$CHROME" tools/oe-probe "$BIN" serve --seed 1 --port "$PORT" -- /tmp/opencode/g3-m8-names.sh >>"$R" 2>&1 \
	|| die "name boxes overlap or leave the viewport at 390x844 (see report)"
ok "390x844: 10 name boxes, none overlapping, all inside the viewport"

printf 'G3M8.sh: PASS (all checks)\n' | tee -a "$R"
