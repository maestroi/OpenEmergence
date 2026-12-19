# PLAN — OpenEmergence goal 2, "a living village"

## How to read this ladder

- Items are `- [ ]` checkboxes in ACCEPTANCE.md milestone order. An item carries the label of the
  ACCEPTANCE milestone it delivers (`M4` completes ACCEPTANCE M4); a step on the way to a milestone
  a later item completes carries that milestone plus a letter (`M1a`, `M1b`, then `M1`). Items that
  serve no single milestone (`[checks]`, `[devops]`, `[ux]`) carry no M label, except the final
  release play, which is its own milestone `M8`, numbered after the last ACCEPTANCE milestone (`M7`).
  Items are never numbered in plan order.
- The first item group is the walking skeleton and the MVP in one: ACCEPTANCE M1 *is* the MVP (the
  real-PixiJS village a person can open), reached through visible rungs `M1a`/`M1b`. There is no
  throwaway pre-M1 work. Then the ladder deepens milestone by milestone (M2…M6) and polishes last
  (M7 + release prep + the final play).
- Each item is one thing a person can see or run, about an hour of work; a session works on an item
  until its `(check: ...)` passes and may take several sessions. Never slice a milestone into
  internal steps nobody can see. A milestone whose only check is a person uses a headless-proxy
  check on the item and the real blind `[ux]` play after it.
- Small `- [ ] fix: ...` items are added only for one failing or weak check after a milestone
  closed; none are planned up front.
- Checks are headless and need no human action: artifacts (logs, saves, metrics, screenshots,
  clones) go under `/tmp/opencode`, never in the repo; each yardstick script's text report goes to
  `$(git rev-parse --git-dir)/openloop-evidence/M<m>.txt`. No check pushes a tag, merges a PR or
  publishes a release (Rulings below).
- `[ux]` comes after each group of milestones once a person can really use the product: after M1
  (first usable — the PixiJS village in a browser), after the M2–M3 group (phone + real landscape),
  after M4 (memory/relationships/`give`), after the M5–M6 group (model mode + replay). The last
  group (M7 + release prep) takes its user check in the final `M8` release play — a separate `[ux]`
  there would do the same work.

## Contracts the checks rely on

The checks below pin these observable shapes; internals may vary, these may not.

- CLI: `openemergence serve [--seed N] [--port P] [--load FILE] [--llm stub|URL --model NAME]
  [--llm-parallel N] [--llm-timeout D]` prints `seed N` on its first line then `open
  http://localhost:P`. `openemergence run [--seed N] --ticks T [--rain-at TICK] [--llm ... --model
  NAME] [--no-memory] [--save FILE] [--metrics FILE]` prints `seed N`, feed lines, `survivors: N`,
  `state: <hex>`, exits 0. `openemergence replay FILE` prints `state: <hex>` + `replay ok` (exit 0)
  or `tick N differs` (exit 1). `openemergence --version` prints the root `VERSION` file's content
  alone. New goal-2 flags: `--llm-parallel` (default 2) and `--llm-timeout` (default 30s) on `serve`
  and `run`; `--no-memory` on `run` (GOAL "Memory").
- Metrics JSON (`run --metrics FILE`): `{terrain:{...counts...}, days:[{day, population, food,
  actions{...}}], sources:{model, stub, fallback}}` — terrain counts added by M3 (`run --seed N
  --ticks 0 --metrics` reports them), source counts added by M5 (GOAL outcome 5).
- `GET /api/state`: goal 1's shape plus, per villager, `memories[]` (newest first, ≤20) and
  `relations` (friends/rivals with scores, M4); `feed[]` entries are strings `Name: action — reason
  (model|stub|fallback: <why>)` (GOAL L10, M5). `POST /api/pause|play|speed|rain|save` unchanged.
- Save JSON: `{seed, tick, rng, tiles, bushes, field, villagers, memories, relations, decisions[{tick,
  villager, action, target, say, reason, source}], god[{tick, action}], rainUntil, hashes[]}` —
  memories, relationship scores and per-tick hashes all covered (M4/M6). `replay` never calls a model.
- Page proof tooling on this box (verified 2026-12-19): static renders via
  `/home/openloop/.local/bin/chrome-headless-shell --headless --disable-gpu --no-sandbox
  --screenshot=F --window-size=W,H URL` + a PIL pixel census; taps/viewports via `playwright-core`
  (`/tmp/opencode/uitest`) against `/home/openloop/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome`.
  The yardstick scripts own that machinery; `[ux]` testers drive the real browser like a person.
- Stopping `serve` is proxied by SIGTERM (the Ctrl+C proxy) plus the port refusing connections
  (`curl --max-time 2` → rc 7). Port 8080 is the OpenLoop harness — use 8901+.

## Rulings

- **PixiJS vendoring is reinstated (overrides goal 1's no-downloaded-library ruling).** Goal 2's
  GOAL.md Constraint states plainly: "Commit the prebuilt `pixi.min.js` from the REFERENCES.md URL
  under `web/vendor/` with its MIT `LICENSE`. GOAL.md requires this file: it is not a forbidden
  download." So `web/vendor/pixi.min.js` + `web/vendor/LICENSE` are committed from the REFERENCES.md
  URLs in M1a, goal 1's plain-canvas drawing and its hand-written `Graphics`/`Text` look-alikes are
  gone, and goal 1's `checks/M3.sh` "no `web/vendor/`, no `PIXI`" assertions are retired (Rulings of
  `goals/01-…/PLAN.md`, superseded here). No Node toolchain, no bundler, no runtime CDN.
- **`getContext` assertions scope to hand-written files (M1a ruling — NOTES, 2026-12-19).** Two
  sessions downloaded the same byte-identical `pixi.min.js` (jsdelivr `pixi.js@8`, 919,821 bytes,
  sha256 `f049bd1a…`) and proved it contains 43 `getContext` occurrences, so a recursive `! grep -rq
  getContext web/` can never pass alongside GOAL.md's vendoring requirement; that false premise made
  M1a's first two dispatches stop with no workaround. Every `getContext` assertion in this ladder now
  greps only the hand-written `web/index.html` and `web/app.js`; `web/vendor/` is exempt by
  construction. Goal 1's `checks/M3.sh` "no `web/vendor/`" die is retired by the ruling above and is
  only rewritten by the `[checks]` increment.
- **Tags, releases and merges are human acts** and wait for this goal to be met. ACCEPTANCE M7's
  "release on tag `v0.2.0`: linux x86_64 binary with the CHANGELOG section as notes" and GOAL's
  "Done means: a release on tag `v0.2.0`" are therefore rewritten to a **local proof**: the release
  workflow exists and parses, its steps are reproduced locally (tag-vs-VERSION match, linux build,
  CHANGELOG-notes extraction), a local build with the manifest's version prints it, and CHANGELOG has
  the `## 0.2.0` section. No check pushes a tag, merges a PR or publishes a release. CHECKS.md's
  release-prep gate already holds no tag/release/merge check, so nothing to retire beyond that.
- **"The manifest's version" is the root `VERSION` file** — the single source for `--version`, the
  release workflow, the Dockerfile and the CHANGELOG section. It is bumped to `0.2.0` in M7.
- **A real headless browser exists** (`chrome-headless-shell`, plus playwright chromium — verified
  above), superseding goal 1's "no browser" ruling's fallback clause: page milestones are proven by
  headless proxies (served assets, state API, screenshot census, playwright taps), and the `[ux]`
  items are the real play by a tester blind to the author's notes.
- **Goal 1's `checks/M1–M8.sh` are goal 1's yardsticks.** The `[checks]` increment rewrites
  `checks/M1.sh`…`checks/M7.sh` for goal 2's milestones and retires `checks/M8.sh` (goal 1 is
  archived in git history and `goals/01-…/`); CHECKS.md is rewritten to match. Nothing tests PLAN.md
  or the loop's own files.
- **M5a's `[x]` is a false green; its work is folded into the M5 item (2026-12-19 lead).** The tick
  commit 4e77410 changed only PLAN.md; `--llm-parallel`/`--llm-timeout` match no `*.go` file (wiki
  [[Background model requests]]: `serve --llm-parallel 2` → "flag provided but not defined"), and
  M5a's gate passed on goal-1 tests matching its regex (`Timeout`→`TestM7ClientTimeoutFallsBack`,
  `Paced`→`TestPacedHandlerAdvances`) — the `^--- PASS` guard only requires ≥1 PASS. No re-verify
  item: the one-per-run rule blocks fix/re-verify/[ux] items while M8's `[ux]` is unchecked, and
  M5.sh's literal-name gates (TestParallel/TestSlowServer…) are the real gate — they cannot pass
  vacuously, so the M5 item carries the flags + background asks and stays red until they land.

## The ladder

- [x] M5a Background model requests: `--llm-parallel N` (default 2) and `--llm-timeout D` (default
  30s) gate how many requests are open at once; against a fake server answering every request after 3
  s the clock still advances 2 ticks/s at 1×, never more than N requests are open, and a villager
  waiting keeps its current action (check: go test ./internal/llm -run 'Parallel|Timeout|SlowServer' -count=1 -v | grep -q '^--- PASS' && go test ./cmd/openemergence -run 'Paced|Parallel' -count=1 -v | grep -q '^--- PASS')
- [x] M5b Model surface and safety: while a villager waits its panel says `thinking…`; the feed marks
  each decision's source (`(model)`, `(stub)`, `(fallback: timeout)`); requests send `response_format:
  {"type":"json_object"}` and only `content` is parsed (`reasoning_content` ignored); a prose reply
  counts as failed and triggers the fallback; in headless `run` the world waits for each reply
  (check: go test ./internal/llm -run 'JsonObject|Reasoning|Prose|Fallback' -count=1 -v | grep -q '^--- PASS' && go test ./cmd/openemergence -run 'Thinking|SourceMark' -count=1 -v | grep -q '^--- PASS')
- [x] M5 Slow model never stalls — reworks the background-model-requests area as a whole (the paced
  serve loop in `cmd/openemergence` around `stepWorldPaced`, plus `internal/llm`'s HTTP client;
  subsumes the false-green M5a, whose `[x]` is unearned — tick 4e77410 touched only PLAN.md and its
  gate passed on goal-1 tests): backgrounded, bounded-parallel asks gated by `--llm-parallel N`
  (default 2) and `--llm-timeout D` (default 30s) so the clock keeps 2 ticks/s against the 3 s fake
  server, never more than N requests are open at once, waiters keep their current action, each reply
  is applied at its arrival tick and the save records that tick, the metrics count `model`/`stub`/
  `fallback` sources, and over 600 ticks most decisions come from the model; `sh checks/M5.sh`'s
  literal-name gates (TestParallel/TestSlowServer in llm + cmd) cannot pass vacuously
  (check: sh checks/M5.sh)
- [x] M6 Exact replay preserved — reworks the replay/save area as a whole (`replay` in
  `cmd/openemergence/replay.go` + `internal/sim/replay.go`, the save/hash contract in
  `internal/sim/save.go` + `StateHash`, and `checks/M6.sh`'s request-count window): recorded
  2026-12-19 and re-verified twice (same-duration bisection), the named defect does not exist —
  replay is decision-only since a8f66de (no HTTP in the replay path; with serve paused the fake's
  requests stay flat and `replay ok` prints the save's last hash); what cannot pass on a correct
  product is the yardstick's measurement: its `[ n0 = n1 ]` window counts serve's own required
  background traffic (serve ticks 16× and is killed only after the assertion), and the tamper
  probe replays clean because `StateHash` covers world state, not the decision log, over the
  fake's all-idle replies. Behaviour it must have: `replay FILE` re-applies the save's recorded
  decisions with zero model calls, proven with the requests attributable to the replay process
  alone — repair M6.sh's window in place keeping its intent, per LESSONS' rule that
  mechanically-broken checks may be repaired in place (the assertion measures replay, never
  relaxed); the hash covers the decision log so a tampered decision prints `tick N differs` and
  exits 1; `serve --load FILE` continues the saved world (tick >= saved); goal 1 saves need not
  load; the save, metrics and hash keep covering memories, relations, `decisions[].source` and
  per-tick hashes; re-add the `sh checks/M6.sh` step to ci.yml when closing (devops 1/3 ruling)
  (check: sh checks/M6.sh)
- [x] M7 CI release README done — completes M7: CI runs goal 1's CI plus the seeds 1–20 terrain check
  and the slow-model test; `VERSION` says 0.2.0; the release workflow's steps are proven locally (a
  local build with the manifest's version prints it — no tag is pushed); README covers the phone
  layout, memory, relationships, `give`, `--llm-parallel`/`--llm-timeout` and pointing `serve` at
  llama-server; no binaries/saves/metrics committed; `./verify.sh` passes (check: sh checks/M7.sh)
- [x] [devops] Release prep: README covers every user-facing feature of GOAL.md, CHANGELOG.md has
  this goal's section for a version newer than the last release, ARCHITECTURE.md and TRY-IT.md match
  the code (check: grep -q "^## $(cat VERSION)" CHANGELOG.md && grep -qiE "phone|mobile" README.md && grep -qi "memor" README.md && grep -qi "relation" README.md && grep -qw "give" README.md && grep -q -- "--llm-parallel" README.md && grep -q -- "--llm-timeout" README.md && grep -qi "llama" README.md)
- [x] fix: refresh the prebuilt `./openemergence` in the repo root so running it is the 0.2.0 product:
  `--version` prints the VERSION file and the served page is the PixiJS page with `web/vendor` served
  (check: `(./openemergence serve --port 8975 >/dev/null 2>&1 & sleep 1.5; curl -sf http://localhost:8975/vendor/pixi.min.js -o /dev/null && ./openemergence --version | grep -qx "$(cat VERSION)"; rc=$?; kill $! 2>/dev/null; exit $rc)`)
- [ ] M8 [ux] Release play: a fresh tester, blind to the author's notes, installs the product the way
  the README says and uses it like a first-time person (plays it), and judges whether it is what such
  a person expects (no check: the play is the check)
- [ ] fix: phone layout keeps the map inside the viewport on a real phone — with mobile emulation (390×844, deviceScaleFactor 2) active at page load the map canvas fits the page width, the whole 64×64 map is visible and the page has no horizontal scroll (check: `(./openemergence serve --port 8979 >/dev/null 2>&1 & SP=$!; sleep 1.5; ~/.local/bin/chrome-headless-shell --headless --no-sandbox --disable-gpu --remote-debugging-port=9226 about:blank >/dev/null 2>&1 & CP=$!; sleep 2; node -e 'const q=u=>fetch(u).then(r=>r.json());(async()=>{const ts=await q("http://127.0.0.1:9226/json/list");const ws=new WebSocket(ts.find(t=>t.type==="page").webSocketDebuggerUrl);await new Promise((r,j)=>{ws.onopen=r;ws.onerror=j});let id=0;const p=new Map();ws.onmessage=e=>{const m=JSON.parse(e.data);if(m.id&&p.has(m.id)){p.get(m.id)(m);p.delete(m.id)}};const s=(m,pr={})=>new Promise(r=>{const i=++id;p.set(i,r);ws.send(JSON.stringify({id:i,method:m,params:pr}))});await s("Page.enable");await s("Runtime.enable");await s("Emulation.setDeviceMetricsOverride",{width:390,height:844,deviceScaleFactor:2,mobile:true});await s("Page.navigate",{url:"http://localhost:8979/"});await new Promise(r=>setTimeout(r,2500));const r=await s("Runtime.evaluate",{expression:"document.documentElement.scrollWidth<=document.documentElement.clientWidth",returnByValue:true});process.exit(r.result.result.value?0:1)})()'; rc=$?; kill $CP $SP 2>/dev/null; exit $rc)`)
- [ ] [ux] re-check: phone 390×844 with dsf-2 emulation at load has no horizontal scroll and the map fully visible — M8-1219-1853 play steps 07 (measured canvas 600px in a 390px viewport) and its 07-phone-layout.png frame shows the clipped map.
