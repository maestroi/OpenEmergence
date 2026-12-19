# Plan archive (finished increments moved out of PLAN.md)

## The ladder

- [x] M1a Walking skeleton, rung 1, first half — vendored PixiJS loads on the page: download the
  prebuilt `pixi.min.js` from `https://cdn.jsdelivr.net/npm/pixi.js@8/dist/pixi.min.js` (NOTES pins
  this exact byte-identical download: 919,821 bytes, sha256 `f049bd1a…`; REFERENCES.md retired the
  link, so the URL lives here) and the package's MIT LICENSE
  (`https://cdn.jsdelivr.net/npm/pixi.js@8/LICENSE`), commit both under `web/vendor/`; make
  `web/index.html` load `/vendor/pixi.min.js` ahead of `/app.js`; the hand-written look-alikes keep
  drawing the map unchanged for now; `serve` still prints `seed N` then the open line (check: go
  build -o /tmp/opencode/oe-m1a1 ./cmd/openemergence && test -s web/vendor/pixi.min.js && test -s
  web/vendor/LICENSE && grep -q "vendor/pixi.min.js" web/index.html && printf 'test "$(curl -sf
  "$OE_PROBE_URL/vendor/pixi.min.js" | wc -c)" -gt 100000\n/home/openloop/.local/bin/chrome-headless-shell --headless --disable-gpu --no-sandbox --screenshot=/tmp/opencode/oe-m1a1.png --window-size=1280,800 "$OE_PROBE_URL/" >/dev/null 2>&1\npython3 -c "from PIL import Image; im=Image.open('\''/tmp/opencode/oe-m1a1.png'\'').convert('\''RGB'\''); assert len(set(im.getdata()))>50, '\''map not drawn'\''"\n' >/tmp/opencode/oe-m1a1.sh && tools/oe-probe /tmp/opencode/oe-m1a1 serve --seed 1 --port 8901 -- /tmp/opencode/oe-m1a1.sh)
- [x] M1a Walking skeleton, rung 1, second half — real PixiJS draws the world (thinnest end-to-end
  path through every ARCHITECTURE.md module: `cmd` serves the embedded `web/`, `sim` supplies the
  map, `llm` stub drives it, `web/` renders it, `version.go` reports it): rewrite `web/app.js` to
  build a `PIXI.Application` and draw the 64×64 tile map with `PIXI.Graphics`; delete the `<canvas>`
  `getContext('2d')` drawing and the hand-written `Graphics`/`Text` look-alikes so the vendored
  library is the only renderer; `serve` still prints `seed N` then the open line; the page shows the
  tile map (check: go build -o /tmp/opencode/oe-m1a2 ./cmd/openemergence && grep -q
  "PIXI.Application" web/app.js && grep -q "PIXI.Graphics" web/app.js && ! grep -rq getContext
  web/index.html web/app.js && printf 'curl -sf "$OE_PROBE_URL/" | grep -q "vendor/pixi.min.js"\n/home/openloop/.local/bin/chrome-headless-shell --headless --disable-gpu --no-sandbox --screenshot=/tmp/opencode/oe-m1a2.png --window-size=1280,800 "$OE_PROBE_URL/" >/dev/null 2>&1\npython3 -c "from PIL import Image; im=Image.open('\''/tmp/opencode/oe-m1a2.png'\'').convert('\''RGB'\''); assert len(set(im.getdata()))>50, '\''map not drawn'\''"\n' >/tmp/opencode/oe-m1a2.sh && tools/oe-probe /tmp/opencode/oe-m1a2 serve --seed 1 --port 8905 -- /tmp/opencode/oe-m1a2.sh)
- [x] M1b Walking skeleton, rung 2 — the village lives and responds: villagers as `PIXI.Container`
  sprites with `PIXI.Text` names over them, rain drawn while `state.rain`, `eventMode = 'static'` +
  `pointertap` so a mouse click and a finger tap both select a villager (tapping empty ground clears
  it), the canvas `resizeTo` the window and text renders at the device pixel ratio; the goal-1
  desktop layout is unchanged (map left, side panel right with clock, Pause/Play, speed, Rain, Save,
  selection, feed) (check: go build -o /tmp/opencode/oe-m1b ./cmd/openemergence && grep -q "pointertap" web/app.js && grep -q "eventMode" web/app.js && grep -q "resizeTo" web/app.js && printf 'curl -sf "$OE_PROBE_URL/api/state" | grep -q villagers\n/home/openloop/.local/bin/chrome-headless-shell --headless --disable-gpu --no-sandbox --screenshot=/tmp/opencode/oe-m1b.png --window-size=1280,800 "$OE_PROBE_URL/" >/dev/null 2>&1\npython3 -c "from PIL import Image; im=Image.open('\''/tmp/opencode/oe-m1b.png'\'').convert('\''RGB'\''); px=list(im.getdata()); assert len(set(px))>200 and sum(1 for p in px if p!=px[0])>5000, '\''village not drawn'\''"\n' >/tmp/opencode/oe-m1b.sh && tools/oe-probe /tmp/opencode/oe-m1b serve --seed 1 --port 8902 -- /tmp/opencode/oe-m1b.sh)
- [x] M1 Real PixiJS village — MVP, completes M1: the headless page shows the map and 10 named
  villagers drawn with PixiJS objects; prebuilt `pixi.min.js` + MIT LICENSE committed under
  `web/vendor/`; goal 1's plain-canvas drawing and look-alike classes gone; no `package.json`, no
  runtime CDN URL (check: go build -o /tmp/opencode/oe-m1 ./cmd/openemergence && test -f web/vendor/pixi.min.js && test -f web/vendor/LICENSE && ! test -f package.json && ! grep -rq getContext web/index.html web/app.js && grep -rq PIXI web/app.js && ! grep -rqE "cdn|unpkg|jsdelivr|https?://" web/index.html web/app.js && printf 'curl -sf "$OE_PROBE_URL/api/state" | python3 -c "import json,sys; d=json.load(sys.stdin); assert len(d['\''villagers'\''])==10 and all(v['\''name'\''] for v in d['\''villagers'\''])"\n/home/openloop/.local/bin/chrome-headless-shell --headless --disable-gpu --no-sandbox --screenshot=/tmp/opencode/oe-m1.png --window-size=1280,800 "$OE_PROBE_URL/" >/dev/null 2>&1\npython3 -c "from PIL import Image; im=Image.open('\''/tmp/opencode/oe-m1.png'\'').convert('\''RGB'\''); assert len(set(im.getdata()))>200, '\''map/villagers not drawn'\''"\n' >/tmp/opencode/oe-m1.sh && tools/oe-probe /tmp/opencode/oe-m1 serve --seed 1 --port 8903 -- /tmp/opencode/oe-m1.sh)
- [x] [ux] First real play (right after M1, the first milestone that gives a person something to use
  as intended): a tester, blind to the author's notes, serves `--seed 1` and runs the product like a
  person in the real browser (headless Chromium over CDP against the live server — every asset it
  loads, its polling and its controls), watches the PixiJS village — map, villagers, names, rain —
  selects a villager with a click and a tap, uses Pause/Play and the speed selector, and reports
  whether this is what a person expects from a village simulation, listing what feels wrong (no
  check: the play is the check)

## The ladder

- [x] [checks] The yardstick before the work: rewrite `checks/M1.sh`…`checks/M7.sh`, one small
  script per goal-2 ACCEPTANCE milestone, each encoding that milestone's acceptance check headlessly
  (headless-Chrome screenshot census and playwright taps for page behaviour, httptest fake servers
  for the model — never a real model, no human action, artifacts under /tmp/opencode, report to
  `$(git rev-parse --git-dir)/openloop-evidence/M<m>.txt`, retire `checks/M8.sh`, rewrite CHECKS.md;
  nothing tests PLAN.md or loop files). M1 is already green, so `checks/M1.sh` must pass against the
  current build now — the yardstick is proven by the known-good milestone, not just by existing;
  M2–M7 stay red until their milestone closes and then gate it (check: for m in 1 2 3 4 5 6 7; do test -f checks/M$m.sh && sh -n checks/M$m.sh || exit 1; done && sh checks/M1.sh && ! sh checks/M2.sh)

## The ladder

- [x] [devops] Delivery plumbing 1/3 — CI on push + pull_request: `.github/workflows/ci.yml` runs
  checkout, setup-go (`go-version-file: go.mod`), a Go build cache, and `./verify.sh` (gofmt, vet,
  build, test) — the only steps green on this tree; goal-1's red `checks/M2.sh`/`M6.sh` steps stay out
  until the session closing M2/M6 re-adds its own (check: python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/ci.yml && grep -q "push" .github/workflows/ci.yml && grep -q "pull_request" .github/workflows/ci.yml && grep -q "setup-go" .github/workflows/ci.yml && grep -q "verify.sh" .github/workflows/ci.yml && ! grep -q "checks/M" .github/workflows/ci.yml)
- [x] [devops] Delivery plumbing 2/3 — release proven locally, never by a tag push (ruling: pushing a
  v* tag is a human act, so release.yml is proved by running its steps on this tree): it parses, its
  tag-vs-VERSION gate accepts `v$(cat VERSION)` and rejects `v9.9.9`, the `GOOS=linux GOARCH=amd64
  go build -trimpath` of ./cmd/openemergence prints the manifest version, and CHANGELOG.md's
  `## $(cat VERSION)` section is the release note (check: python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/release.yml && v=v$(cat VERSION) && test "$v" = "v$(cat VERSION)" && test "v9.9.9" != "$v" && GOOS=linux GOARCH=amd64 go build -trimpath -o /tmp/opencode/openemergence-linux-x86_64 ./cmd/openemergence && /tmp/opencode/openemergence-linux-x86_64 --version | grep -qxF "$(cat VERSION)" && rm -f /tmp/opencode/openemergence-linux-x86_64 && grep -q "^## $(cat VERSION)" CHANGELOG.md)
- [x] [devops] Delivery plumbing 3/3 — fresh clone builds and runs from the README alone (`VERSION`
  stays the manifest of record): a fresh clone's `go build -o openemergence ./cmd/openemergence`
  produces a binary whose `--version` prints the manifest version (check: rm -rf /tmp/opencode/oe-rel-clone && git clone -q . /tmp/opencode/oe-rel-clone && go build -C /tmp/opencode/oe-rel-clone -o openemergence ./cmd/openemergence && /tmp/opencode/oe-rel-clone/openemergence --version | grep -qxF "$(cat VERSION)")

## The ladder

- [x] M2a Phone layout structure: a `viewport` meta (`width=device-width, initial-scale=1`) and a
  <700-CSS-pixel layout — map fills the width at top, one row of Pause/Play + speed + Rain + Save
  under it, then the selected villager, then the event feed; no zooming or sideways scrolling; every
  button ≥44 CSS px; at 1280×800 the desktop layout is unchanged (check: go build -o /tmp/opencode/oe-m2a ./cmd/openemergence && grep -q "viewport" web/index.html && printf '%s\n' "node -e 'const {chromium}=require(\"/tmp/opencode/uitest/node_modules/playwright-core\");(async()=>{const b=await chromium.launch({executablePath:\"/home/openloop/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome\",args:[\"--no-sandbox\"]});const p=await b.newPage({viewport:{width:390,height:844}});await p.goto(process.env.OE_PROBE_URL+\"/\");const r=await p.evaluate(()=>({sw:document.documentElement.scrollWidth,iw:window.innerWidth,btn:[...document.querySelectorAll(\"button\")].every(x=>x.getBoundingClientRect().height>=44)}));await b.close();if(!(r.sw<=r.iw&&r.btn))process.exit(1)})()'" >/tmp/opencode/oe-m2a.sh && tools/oe-probe /tmp/opencode/oe-m2a serve --seed 1 --port 8904 -- /tmp/opencode/oe-m2a.sh)
- [x] M2 Phone layout works — completes M2: at 390×844 the whole map is visible with no horizontal
  scroll and names readable; tapping a villager (within one tile) selects it and tapping empty ground
  clears the selection; at 1280×800 the desktop layout shows. Root cause already known (wiki
  [[Phone layout]], NOTES): the canvas `resizeTo: window` spans the full viewport, so checks/M2.sh's
  desktop panelRight assertion fails even on HEAD and the 390px tap math lands off-tile — size the
  canvas to the map area first, then taps; re-add the `sh checks/M2.sh` step to ci.yml when closing
  (devops 1/3 ruling) (check: sh checks/M2.sh)

## The ladder

- [x] M3a Lakes and river: `serve --seed 1` shows connected water patches and a river running edge to
  opposite edge with grass fords — 2–4 lakes (connected patches of 12–40 water tiles), one river 1–2
  tiles wide with ≥2 grass fords, no lone water tiles — holding for seeds 1–20, wiki [[Checks yardstick]] (check: go test ./internal/sim -run 'TerrainLakes|TerrainRiver|TerrainNoLoneWater' -count=1)
- [x] M3b Forests, bushes and reachability: 3–6 connected forest patches (15–60 tree tiles each), the
  20 berry bushes on grass next to a forest, the 16-tile field and villager starts near the middle on
  grass, and every grass tile reachable from every other — for seeds 1–20, wiki [[Checks yardstick]] (check: go test ./internal/sim -run 'TerrainForests|TerrainBushes|TerrainReachable' -count=1)

## The ladder

- [x] M3 Lakes river forests — completes M3: `run --seed 1 --ticks 0 --metrics m.json` reports the
  terrain counts and a check script runs every Terrain rule for seeds 1–20, wiki [[Checks yardstick]] (check: sh checks/M3.sh)
- [x] [ux] A full session as a person (after the M2–M3 group): a tester, blind to the author's notes,
  plays on a phone viewport (390×844) and a desktop one (1280×800) — the map fills the phone width,
  the control row is reachable by thumb, tapping selects and empty-ground tapping clears, the real
  landscape (lakes, river, forests) is visible — and reports whether the experience matches what a
  person expects from this kind of game, listing what feels wrong (no check: the play is the check)
- [x] M4a Memory: each villager remembers up to 20 events (oldest dropped first) — meals, meetings
  and speech, a bush found empty (with its tile), rain starting, food received, the last berries taken
  from a bush it walked to, a death it saw — and the selected villager's panel shows its memories
  newest-first; the model gets the 8 newest memories plus every memory about adjacent villagers
  (check: go test ./internal/sim -run 'Memory' -count=1 -v | grep -q '^--- PASS' && go test ./cmd/openemergence -run 'Memory' -count=1 -v | grep -q '^--- PASS')

## The ladder

- [x] M4b Relationships: every pair has a one-sided score −100..100 from 0; talking +5 both, `give`
  +15 for the receiver's score of the giver, berries stolen from a bush one walked to −10; ≥30 is a
  friend, ≤−30 a rival; the panel lists a villager's friends and rivals with their scores and the
  model gets the scores of adjacent villagers (check: go test ./internal/sim -run 'Relation' -count=1 -v | grep -q '^--- PASS')

## The ladder

- [x] M4c `give` and stub memory rules: new `give` action hands 1 carried food/berry to an adjacent
  villager; the stub gives when an adjacent friend has hunger >70 and it carries ≥3; the stub skips a
  bush it found empty in the last 36 ticks; `--no-memory` turns memory off (check: go test ./internal/sim -run 'Give|StubMemory' -count=1 -v | grep -q '^--- PASS' && go build -o /tmp/opencode/oe-m4c ./cmd/openemergence && /tmp/opencode/oe-m4c run --seed 1 --ticks 200 --no-memory | grep -q "^survivors:")

## The ladder

- [x] M4 Memory relationships give — completes M4: `run --seed 1 --ticks 10000 --metrics m.json`
  (stub) ends with all 10 alive, at least one pair of friends (score ≥30) and at least one `give`
  action, and gathers that fail on an empty bush are fewer than with `--no-memory` (check: sh checks/M4.sh)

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

## The ladder

- [x] M7 CI release README done — completes M7: CI runs goal 1's CI plus the seeds 1–20 terrain check
  and the slow-model test; `VERSION` says 0.2.0; the release workflow's steps are proven locally (a
  local build with the manifest's version prints it — no tag is pushed); README covers the phone
  layout, memory, relationships, `give`, `--llm-parallel`/`--llm-timeout` and pointing `serve` at
  llama-server; no binaries/saves/metrics committed; `./verify.sh` passes (check: sh checks/M7.sh)

## The ladder

- [x] [devops] Release prep: README covers every user-facing feature of GOAL.md, CHANGELOG.md has
  this goal's section for a version newer than the last release, ARCHITECTURE.md and TRY-IT.md match
  the code (check: grep -q "^## $(cat VERSION)" CHANGELOG.md && grep -qiE "phone|mobile" README.md && grep -qi "memor" README.md && grep -qi "relation" README.md && grep -qw "give" README.md && grep -q -- "--llm-parallel" README.md && grep -q -- "--llm-timeout" README.md && grep -qi "llama" README.md)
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

- [x] fix: refresh the prebuilt `./openemergence` in the repo root so running it is the 0.2.0 product:
  `--version` prints the VERSION file and the served page is the PixiJS page with `web/vendor` served
  (check: `(./openemergence serve --port 8975 >/dev/null 2>&1 & sleep 1.5; curl -sf http://localhost:8975/vendor/pixi.min.js -o /dev/null && ./openemergence --version | grep -qx "$(cat VERSION)"; rc=$?; kill $! 2>/dev/null; exit $rc)`)
- [x] fix: phone layout keeps the map inside the viewport on a real phone — with mobile emulation (390×844, deviceScaleFactor 2) active at page load the map canvas fits the page width, the whole 64×64 map is visible and the page has no horizontal scroll (check: `(./openemergence serve --port 8979 >/dev/null 2>&1 & SP=$!; sleep 1.5; ~/.local/bin/chrome-headless-shell --headless --no-sandbox --disable-gpu --remote-debugging-port=9226 about:blank >/dev/null 2>&1 & CP=$!; sleep 2; node -e 'const q=u=>fetch(u).then(r=>r.json());(async()=>{const ts=await q("http://127.0.0.1:9226/json/list");const ws=new WebSocket(ts.find(t=>t.type==="page").webSocketDebuggerUrl);await new Promise((r,j)=>{ws.onopen=r;ws.onerror=j});let id=0;const p=new Map();ws.onmessage=e=>{const m=JSON.parse(e.data);if(m.id&&p.has(m.id)){p.get(m.id)(m);p.delete(m.id)}};const s=(m,pr={})=>new Promise(r=>{const i=++id;p.set(i,r);ws.send(JSON.stringify({id:i,method:m,params:pr}))});await s("Page.enable");await s("Runtime.enable");await s("Emulation.setDeviceMetricsOverride",{width:390,height:844,deviceScaleFactor:2,mobile:true});await s("Page.navigate",{url:"http://localhost:8979/"});await new Promise(r=>setTimeout(r,2500));const r=await s("Runtime.evaluate",{expression:"document.documentElement.scrollWidth<=document.documentElement.clientWidth",returnByValue:true});process.exit(r.result.result.value?0:1)})()'; rc=$?; kill $CP $SP 2>/dev/null; exit $rc)`)
- [x] M8 [ux] Release play: a fresh tester, blind to the author's notes, installs the product the way
  the README says and uses it like a first-time person (plays it), and judges whether it is what such
  a person expects (no check: the play is the check)

- [x] [checks] done-gate set in one yardstick — reworks the done-gate regression area as a whole
  (NOTES.md records the diagnosis: the five gate assertions all pass on this tree; the refiled
  item's gate command dies in the loop's shell at the first inner backtick, so the set gets one
  backtick-free entry): new `checks/donegate.sh` re-runs the entire delivery-plumbing done-gate —
  `sh checks/M1.sh`; the M1–M8 syntax-then-run ladder (`test -f checks/M$m.sh && sh -n checks/M$m.sh`
  for m = 1..8, then `sh checks/M1.sh`); `sh checks/M8.sh`; the M1–M7 ladder ending
  `sh checks/M1.sh && ! sh checks/M2.sh`; and ci.yml parsed as YAML carrying push, pull_request,
  setup-go and verify.sh with no `checks/M` reference in it — the first failing assertion fails the
  script (nothing weakened: the same five assertions, same yardstick scripts and ci.yml), and its
  text report goes to `$(git rev-parse --git-dir)/openloop-evidence/donegate.txt`
  (check: sh checks/donegate.sh)
- [x] regression [ci]: GitHub CI fails on the pushed branch: workflow "CI" failure (https://github.com/maestroi/OpenEmergence/actions/runs/50532133461): failed job "verify" step "verify (gofmt, go vet, go build, go test)". The failed steps' log is in .git/openloop-ci-failed.log (if present): read it first. Read the workflow file, then reproduce the failing step locally the way the runner runs it (a fresh clone in a temp dir, no terminal: stdin from /dev/null, `setsid`, no TERM; only the tools the workflow installs) and fix the cause in the code or tests; never weaken or skip the check in the workflow. (check: `/home/openloop/.local/bin/openloop ci`)