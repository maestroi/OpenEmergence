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
