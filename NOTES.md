# Notes (older entries: NOTES-archive.md)

## goal-7 M8a release prep docs for 0.9.0 (2026-12-25): CHANGELOG section, README chapter, ARCHITECTURE rule count — additive only, manifest stays 0.8.0 until M8b
- [openloop] Attempt 1 reverted (changed `cmd/openemergence/m7_version_test.go` — M8b's pin, code-role work); the plan split M8 into M8a (this item, docs only), M8b (VERSION + pins, code) and M8c (`checks/G7release.sh`). Reused the reverted patch's CHANGELOG and README text with three corrections: the town day range (day 48 to 79 belongs to the four dry seeds 512/612/621/650 — evidence `.git/openloop-evidence/G7town.txt` — not to seeds 1-5, whose seed 1 is ~day 43-44 per the QA note), the `tool_speed` wording (the work counts two where it counted one in `tool_speed` percent of ticks, not "50 percent fewer ticks"), and the Known line attributed to the blind town play without promising a fix (no open item owns it).
- CHANGELOG.md gains `## 0.9.0` directly above `## 0.8.0` (release.yml extracts the manifest version's section verbatim; VERSION still 0.8.0, so the section waits for M8b's bump — no move needed, `git tag -l` head is v0.8.0 and 0.9.0 is the next minor). README chapter renamed "A village that evolves" → "A village that evolves with the pit" with a "The quarry pit, the town and the tools" subsection covering the stages, the town (45 people, food 4 days, 100 wood, 60 stone), the pit (12 wood, `pit_at` 20, `pit_work` 10), the workshop (20/10/30), the tools (`tool_wood` 2, `tool_stone` 1, `tool_work` 12, `tool_uses` 60, `tool_speed` 50), first-things-first and the page/run/metrics surfaces; the page's top-bar line names `tools 12`; "36 rules ship" → 44 (measured: `openemergence rules` counts 44). ARCHITECTURE.md "Seventeen rules ship" → Forty-four (same measurement). Docker/swarm `0.8.0` examples and TRY-IT.md left untouched — M8b re-records them with the bump.
- Workflows: no change needed. ci.yml already runs `sh checks/G7town.sh 512 650` after `./verify.sh`, push narrowed to `branches: [main]` beside `pull_request:`, Go build cache on, steps verified locally (NOTES 2026-12-23/25); release.yml builds `openemergence-linux-x86_64` on a pushed `v*` tag, checks the tag against the VERSION manifest, extracts the CHANGELOG section as the release notes (`action-gh-release` `body_path`) and publishes the ghcr image. Both parse as YAML (python3 yaml.safe_load); actionlint not installed here.
- Item check: `grep -q '^## 0.9.0' CHANGELOG.md && grep -qi 'a village that evolves' README.md` → PASS (commit c435911, docs only; no source, test, check or verify.sh touched).
- **Fresh-clone proof** (README install + run followed verbatim, `git clone . $(mktemp -d)` of commit c435911 into /tmp/opencode/oe-fresh-Ofuidi):
      $ go build -o openemergence ./cmd/openemergence     # prints nothing
      $ ./openemergence --version
      0.8.0                                              # manifest unchanged until M8b
      $ ./openemergence rules | python3 -c 'import json,sys; print(len(json.load(sys.stdin)["rules"]), "rules")'
      44 rules
      $ ./openemergence run --seed 1 --ticks 1440 --metrics m.json | tail -3
      focus: Qmonia: sleeping: tired (energy 80)
      survivors: 27
      state: d29c3f437482c25b                           # same hash as the earlier proof — deterministic
      $ ./openemergence serve --seed 42 --port 8931 &   # 8080 taken; README: any free port works with --port
      seed 42
      open http://localhost:8931
      $ curl -s http://localhost:8931/api/state | python3 -c '...'
      day 0 - villagers 20 - village keys: ['births', 'capacity', 'deaths', 'fish', 'food', 'food_days', 'population', 'sites', 'sleeping_outside', 'stage', 'stone', 'tools', 'wood']
      $ curl -s -o /dev/null -w 'healthz %{http_code}\n' http://localhost:8931/healthz
      healthz 200
      $ kill $! ; port check
      port closed after stop
- **Suggested tag: `v0.9.0`** — after M8b bumps VERSION to 0.9.0 and re-records the pins, a human pushes the tag; release.yml checks it against the manifest, builds the linux x86_64 binary and publishes it with the `## 0.9.0` CHANGELOG section as notes. No tag pushed, no release made — a human acts.
- [qa] QA-PASS M8a (docs-only, additive): claims true, goal met. | - git diff 8ea2ea5..HEAD: only CHANGELOG.md (+46), README.md, ARCHITECTURE.md (1 line), NOTES.md; VERSION still 0.8.0; `## 0.9.0` sits directly above `## 0.8.0`; README line 386 "## A village that evolves with the pit" covers stages/town/pit/workshop/tools with the rule values; ARCHITECTURE says "Forty-four rules ship". | - ./verify.sh -> "verify: OK" VERIFY_RC=0 (loop's grep check not re-run, per instructions). | - /tmp/qa-oe rules -> 44 rules, defaults town 1, pit_work 10, pit_at 20, tool_wood 2, tool_stone 1, tool_work 12, tool_uses 60, tool_speed 50 — exactly the numbers the docs quote; run --seed 1 --ticks 1440 -> state d29c3f437482c25b, survivors 27 (fresh-clone proof reproduced); serve --port 8931 -> healthz 200, /api/state stage wooden camp + village.tools, port closed after stop; release.yml extracts the CHANGELOG section as release notes (body_path). | - Notes: ACCEPTANCE M8 (version 0.9.0 + pins + checks/G7release.sh) is not met by this increment by design — M8b/M8c own it; checks/G7release.sh does not exist yet. Minor: README's "day 48 to 79" — evidence G7town.txt shows towns on day 50/51/78/79 (48 not seen in a partial grep); bookkeeping only, no behaviour claim broken.
- [qa] reopened "M8b [code] Bump VERSION to 0.9.0 and re-record every pin in the same increment so the suite stays green: the literal in `cmd/openemergence/m7_version_test.go` (a test file — this increment is code-role work; the first M8 attempt failed because devops changed it), `checks/M7.sh`, `checks/G3M8.sh`, `checks/G4M8.sh`, `checks/G5M8.sh`, `checks/G6M10.sh`, `deploy/stack.yml`, `TRY-IT.md` and the README's `0.8.0` examples; a fresh local build's `--version` prints 0.9.0 (no tag, no release). (check: `go test ./cmd/openemergence -run '^TestM7VersionFlagPrintsCurrentManifest$' -count=1 -v 2>&1 | grep -q '^--- PASS: TestM7VersionFlagPrintsCurrentManifest'`)": QA failed: M8b not met: VERSION still 0.8.0 (clean tree, no bump commit) and all listed pins still say 0.8.0 — m7_version_test.go literal, checks/M7.sh, G3M8.sh, G4M8.sh, G5M8.sh, G6M10.sh (asserts VERSION "must say 0.8.0"), deploy/stack.yml, TRY-IT.md, README; a fresh build prints 0.8.0, not 0.9.0. | The check is too weak: it only compares --version output to the test's own literal, both untouched at 0.8.0, so it passes on a virgin tree — it tests neither 0.9.0, nor VERSION, nor the other eight pins, so it cannot tell done from not-started.

## goal-7 M8b VERSION 0.9.0 + pins (2026-12-25): commit 45cc581, verify green
- Bumped VERSION 0.8.0→0.9.0 and re-recorded every pin in one increment: `cmd/openemergence/m7_version_test.go` literal, `checks/M7.sh` (incl. the `^## 0.9.0` CHANGELOG grep — the section landed in M8a), G3M8/G4M8/G5M8/G6M10.sh (G6M10's pin-grep pattern needed a second, escaped-dot edit: `0\.8\.0`→`0\.9\.0`), `deploy/stack.yml`, `TRY-IT.md`, README lines 591/613. TDD: new `cmd/openemergence/m8b_version_bump_test.go` (manifest says 0.9.0, five pins carry 0.9.0, fresh build prints it) run red first on the virgin tree (`VERSION manifest says "0.8.0", want 0.9.0` + five pin errors), green after the bump.
- Evidence (real output):
      $ go test ./cmd/openemergence -run '^TestM7VersionFlagPrintsCurrentManifest$' -count=1 -v 2>&1 | grep '^--- PASS'
      --- PASS: TestM7VersionFlagPrintsCurrentManifest (0.32s)
      $ go build -o /tmp/opencode/oe-m8b ./cmd/openemergence && /tmp/opencode/oe-m8b --version
      0.9.0
      $ ./verify.sh  ->  verify: OK   (after one gofmt -w on the new test file)
      $ sh checks/M7.sh; sh checks/G3M8.sh; sh checks/G4M8.sh; sh checks/G5M8.sh; sh checks/G6M10.sh  ->  M7 PASS, G3M8 PASS, G4M8 PASS, G5M8 PASS, G6M10 PASS
- No tag pushed, no release made — a human acts (v0.9.0 suggested tag per M8a notes). M8c (checks/G7release.sh) and M9 stay parked below this per DIRECTION.md.
- [qa] QA-PASS M8b: all claims true, goal met. | - VERSION says 0.9.0; fresh build `go build -o /tmp/opencode/oe-qa-m8b ./cmd/openemergence && ... --version` -> 0.9.0; all nine named pins re-recorded (grep: m7_version_test.go, checks/M7.sh incl. `^## 0.9.0` CHANGELOG grep, G3M8/G4M8/G5M8/G6M10.sh incl. escaped-dot pin grep, deploy/stack.yml, TRY-IT.md, README 591/613); new m8b_version_bump_test.go pins manifest+five pins. | - ./verify.sh -> "verify: OK" (VERIFY_RC=0); checks M7/G3M8/G4M8/G5M8/G6M10 -> all PASS; no v0.9.0 tag, clean tree (loop's go test check not re-run, per instructions). | - User-facing surface: only `--version` output changes (0.9.0, exercised on a real build); no UI/timing/input change in this increment. | - Bookkeeping: ACCEPTANCE M8 overall still not met — checks/G7release.sh absent, owned by parked M8c per DIRECTION.md, not by M8b.

## goal-7 M8c checks/G7release.sh — the 0.9.0 release proven locally (2026-12-25): commit 6ae2413, check green, retire nothing
- Added `checks/G7release.sh` (the item's check) and its CHECKS.md bullet; nothing retired. The script asserts exactly the item's four claims: VERSION says 0.9.0; the nine pins M8b re-recorded in the same bump carry 0.9.0 (`cmd/openemergence/m7_version_test.go`, `checks/M7.sh`, `checks/G3M8.sh`, `checks/G4M8.sh`, `checks/G5M8.sh`, `checks/G6M10.sh`, `deploy/stack.yml`, `TRY-IT.md`, README — the M8b list, verified all nine carry `0.9.0`); CHANGELOG carries the `## 0.9.0` section (the release notes release.yml extracts verbatim); ci.yml runs `sh checks/G7town.sh 512 650` after `./verify.sh` (line-order assertion: verify line 43, town line 49 — the step was already there, M8a measured it). Both workflows parse as YAML (python3 yaml.safe_load; actionlint not installed on this box). No tag pushed, no release made — a human acts (suggested tag `v0.9.0` per the M8a note).
- Evidence (real output):
      $ sh checks/G7release.sh
      PASS: VERSION says 0.9.0
      PASS: the nine pins M8b re-recorded carry 0.9.0
      PASS: CHANGELOG carries the '## 0.9.0' section
      PASS: ci.yml runs 'sh checks/G7town.sh 512 650' (line 49) after ./verify.sh (line 43)
      G7release.sh: PASS (all checks)
      RC=0
      # negative controls (/tmp clones, never this tree):
      $ echo 0.8.0 > VERSION && sh checks/G7release.sh
      FAIL: VERSION says 0.8.0, must say 0.9.0 (M8b bumped the manifest)
      CONTROL-A-RC=1
      $ # swap the two run: lines (town step above verify) && sh checks/G7release.sh
      FAIL: ci.yml runs the G7town step (line 43) not after ./verify.sh (line 49)
      CONTROL-B-RC=1
- **Fresh-clone proof** (`git clone . $(mktemp -d)` of commit 6ae2413 into /tmp/opencode/oe-g7rel-fresh-*):
      $ go build -o openemergence ./cmd/openemergence && echo "build: OK"
      build: OK
      $ ./openemergence --version
      0.9.0
      $ sh checks/G7release.sh
      PASS: VERSION says 0.9.0
      PASS: the nine pins M8b re-recorded carry 0.9.0
      PASS: CHANGELOG carries the '## 0.9.0' section
      PASS: ci.yml runs 'sh checks/G7town.sh 512 650' (line 49) after ./verify.sh (line 43)
      G7release.sh: PASS (all checks)
      FRESH-CLONE-CHECK-RC=0
- Scope held: no source, test or verify.sh change (the new check script only reads pins); PLAN.md's M8c line untouched — the loop marks it done. M9 (release play) stays parked below per DIRECTION.md.
- [qa] QA-PASS (M8c, commit 6ae2413 + notes 46fd20d) | - ./verify.sh: gofmt/vet/build/test all pass, "verify: OK", VERIFY-RC=0 (9 packages, log /tmp/qa-verify.log). | - Static claims re-measured: VERSION=0.9.0; all nine pins carry 0.9.0 and zero carry 0.8.0 (grep -c per file); CHANGELOG.md line 7 `## 0.9.0`; ci.yml `run: ./verify.sh` line 43 before `run: sh checks/G7town.sh 512 650` line 49; ci.yml+release.yml parse as YAML (actionlint indeed not installed); CHECKS.md M8c bullet present; diffstat +54/-0 (nothing retired). | - Negative controls reproduced on /tmp clone of 6ae2413: VERSION→0.8.0 gives "FAIL: VERSION says 0.8.0..." RC=1; swapping the two run: lines gives "FAIL: ci.yml runs the G7town step (line 43) not after ./verify.sh (line 49)" RC=1 — the check is not vacuous. | - Fresh clone of HEAD: go build OK, ./openemergence --version prints 0.9.0 (the only user-facing CLI surface this devops increment touches; exercised for real), checks/G7release.sh green RC=0; no v0.9.0 tag exists (latest v0.8.0), tree clean — release left to a human per DIRECTION ruling. | - ACCEPTANCE.md M8 ("version 0.9.0 with its pins, CHANGELOG, README and CI; check checks/G7release.sh") met by the real output above. Minor bookkeeping notes (not rejections): my fresh clone was HEAD 46fd20d (adds only the notes commit) vs the author's 6ae2413, and G7release.sh lacks a trailing newline.
- [ux] M9 release play, fresh tester blind to notes (played first, docs after) | steps: `./openemergence` prints usage exit 2 and `--help` exits 2 "unknown command", as README says; `serve --seed 42 --port 8090` (8080 held by another process; README's free-port advice used); real Chrome at 1280x800 and 390x844 (playwright): pixel map draws, 0 console/page errors; villager row click selects (focus line "sleeping: tired (energy 16)", bars, relationships, day plan); Pause froze tick 121->121 with button flipping to Play, resume ok; Rain and Save live in the desktop `•••` overflow (Rain set state.rain true); admin panel lists all nine new rules (pit_work, pit_at, tool_wood, tool_stone, tool_work, tool_uses, tool_speed, town, evolve); phone row shows pause/rain/save; top bar shows "wooden camp … for a stone village …" and tools via API; pace 1 day = 72 s at 1x as documented | verdicts: M7 met on desktop and phone as far as play can tell (stage, missing line, tools, admin rules, named buildings); M1-M6/M8 are author headless checks, not re-run in a play; first impression good | ranked gaps: 1) adjacent buildings' name labels collide into garbled text ("storehousehouse", "houseorehouse" — two independent runs, seed 42 day 2 on the stale build and day 3 on a fresh build; M7's own check never looks at collisions and no user-runnable check can fail today without inventing one, so recorded, not filed); 2) README presents Rain and Save as page controls but on desktop they hide in `•••` (phone shows them); 3) the repo's root ./openemergence binary was stale (built 03:56, goal-7 source 17:31): no stage/tools/pit rules and run/metrics lack stage — README warns to rebuild, so a from-source or release install is fine: environment note, not a product gap | no fix items filed (nothing blocker-level, no expressible failing check); PLAN.md untouched.
