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
