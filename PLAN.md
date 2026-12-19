# PLAN — OpenEmergence

## How to read this ladder

- Items are `- [ ]` checkboxes in ACCEPTANCE.md milestone order. An item carries the label of the
  ACCEPTANCE milestone it delivers (`M4` completes ACCEPTANCE M4); a step on the way to a milestone
  a later item completes carries that milestone plus a letter (`M3a`, `M3b`, then `M3`). Items that
  serve no single milestone (`[checks]`, `[devops]`, `[ux]`) carry no M label, except the final
  release play, which is its own milestone `M9`, numbered after the last ACCEPTANCE milestone.
- Each item is one thing a person can see or run, about an hour of work; a session works on an item
  until its `(check: ...)` passes and may take several sessions. Never slice a milestone into
  internal steps nobody can see.
- Small `- [ ] fix: ...` items are added only for one failing or weak check after a milestone
  closed; none are planned up front.
- Checks are headless and need no human action: artifacts (logs, saves, metrics, clones) go under
  `/tmp/opencode`, never in the repo. `openloop gate` runs every check.
- `[ux]` comes after each group of milestones once a person can really use the product: after M3
  (first usable), after the M4–M6 group, after M7. The last group (M8 + release prep) takes its
  user check in the final M9 release play — a separate `[ux]` there would do the same work.

## Contracts the checks rely on

The checks below pin these observable shapes; internals may vary, these may not:

- CLI: `openemergence serve [--seed N] [--port P] [--load FILE]` prints `seed N` on its first line,
  then `open http://localhost:P`. `openemergence run [--seed N] --ticks T [--llm ...] [--model NAME]
  [--rain-at TICK] [--save FILE] [--metrics FILE]` prints `seed N`, then feed lines
  `Name: action (reason)`, then `survivors: N`, then `state: <hex>`, exits 0.
  `openemergence replay FILE` prints `state: <hex>` and `replay ok` (exit 0), or `tick N differs`
  (exit 1). `openemergence --version` prints the VERSION file's content alone.
- HTTP JSON: `GET /api/state` → `{seed, tick, day, time, rain, tiles[4096], villagers[{id, name, x,
  y, hunger, energy, health, carry, action, last[{tick, action, target, say, reason}]}], feed[]}`;
  `POST /api/pause`, `POST /api/play`, `POST /api/speed` (1|4|16), `POST /api/rain`,
  `POST /api/save` (→ `{"path": ...}`). The server paces the world itself: 2 ticks/s at 1×, 32 at
  16×. Embedded page at `/` (`index.html`, `app.js`, `vendor/pixi.min.js`).
- Save JSON: `{seed, tick, rng, tiles, bushes, field, villagers, decisions[{tick, villager, ...}],
  god[{tick, action}]}` — replay never calls the model. Metrics JSON: `{days:[{day, population,
  food, actions{move_to, gather, plant, harvest, eat, sleep, talk, idle}}]}`.
- `internal/sim` unit tests are grouped by name (`Needs*`, `Food*`, `Rain*`, ...) so `-run` filters
  work. Stopping `serve` is proxied by SIGTERM (as Ctrl+C) plus the port refusing connections.

## Rulings

- **Tags, releases, merges are human acts** and wait for this goal to be met. Every such ask is
  rewritten to a local proof: the release workflow exists and parses, a local build prints the
  manifest's version, the CHANGELOG has the section. No check pushes a tag, merges a PR or publishes
  a release. ACCEPTANCE M8 already says "checked locally only (no push)"; CHECKS.md does not exist
  yet, so there is no old check to retire.
- **"The manifest's version" is the root `VERSION` file** (0.1.0), the single source for
  `--version`, the release workflow, the Dockerfile and the CHANGELOG section.
- **No GUI/headless browser exists on this machine.** Page milestones are proven by headless proxies
  (served assets, state API, tick pacing, control endpoints); the `[ux]` items after them are the
  real play: the tester uses the closest real-user path available (a real browser if one ever
  exists, otherwise driving the page exactly as a browser would — every asset it loads, its polling
  and controls — against the live server) and reports.

## The ladder

- [x] M1 Walking skeleton — the thinnest path through every ARCHITECTURE.md module, input to what
  the user sees: go.mod (module `openemergence`, Go ≥1.22, stdlib-only server),
  `cmd/openemergence serve` (--seed/--port), `internal/sim` NewWorld/Tick (seeded 64×64 map, 10
  named villagers, ticks advance), `internal/llm` seeded stub Brain (fallback-rule core), `web/`
  minimal plain-JS page (villager dots from `/api/state`) embedded via `embed` and served as one
  file; `serve` prints the seed on its first line then `open http://localhost:8080`, `--port P`
  changes the port, Ctrl+C stops it, same `--seed N` twice prints the same seed
  (check: go build -o /tmp/opencode/oe-m1 ./cmd/openemergence && (/tmp/opencode/oe-m1 serve --seed 42 --port 8901 >/tmp/opencode/oe-m1.log 2>&1 & echo $! >/tmp/opencode/oe-m1.pid) && sleep 2 && head -1 /tmp/opencode/oe-m1.log | grep -q "seed 42" && grep -q "open http://localhost:8901" /tmp/opencode/oe-m1.log && curl -sf http://localhost:8901/ >/dev/null && kill "$(cat /tmp/opencode/oe-m1.pid)" && sleep 1 && ! curl -sf --max-time 2 http://localhost:8901/ >/dev/null && (/tmp/opencode/oe-m1 serve --seed 42 --port 8902 >/tmp/opencode/oe-m1b.log 2>&1 & echo $! >/tmp/opencode/oe-m1b.pid) && sleep 2 && head -1 /tmp/opencode/oe-m1b.log | grep -q "seed 42" && grep -q "open http://localhost:8902" /tmp/opencode/oe-m1b.log && kill "$(cat /tmp/opencode/oe-m1b.pid)")
- [x] [checks] The yardstick before the work: write `checks/M1.sh` … `checks/M8.sh`, one small
  script per ACCEPTANCE.md milestone, each encoding that milestone's acceptance check headlessly
  (headless proxies for page behaviour, fake HTTP servers for the model — never a real model, no
  human action, artifacts under /tmp/opencode, each script's text report to
  `$(git rev-parse --git-dir)/openloop-evidence/M<m>.txt`, nothing testing PLAN.md or loop files);
  they stay red until their milestone closes and then gate it. M1 is already green, so M1.sh must
  pass against the current build now — the yardstick is proven by the known-good milestone, not
  just by existing
  (check: for m in 1 2 3 4 5 6 7 8; do test -f checks/M$m.sh && sh -n checks/M$m.sh || exit 1; done && sh checks/M1.sh)
- [x] [code] Wire the version manifest before the delivery plumbing needs it (attempt 1 on the item
  below was rejected because DevOps may not change sources, and `--version` was not wired up):
  create the root `VERSION` file containing `0.1.0` and add `--version` handling to `main()` in
  `cmd/openemergence/main.go` so the binary prints the VERSION file's content alone (the manifest of
  record per the ruling above), covered by a new `cmd/openemergence/version_test.go` asserting the
  flag's output equals the file content exactly; commit it so a fresh clone carries it
  (check: go build -o /tmp/opencode/oe-ver ./cmd/openemergence && /tmp/opencode/oe-ver --version | grep -qxF "$(cat VERSION)" && go test ./... -count=1 && ./verify.sh)
- [x] [devops] Delivery plumbing near the start: `VERSION` file (0.1.0) as the manifest of record,
  `openemergence --version` prints it, `.github/workflows/ci.yml` (push + pull_request: gofmt, go
  vet, go build, go test), `.github/workflows/release.yml` (v* tag: builds the linux x86_64 binary
  and publishes a GitHub Release with the CHANGELOG section as notes — a person pushes the tag, so
  this is proven locally only), Go entries in `.gitignore`; commit, then prove the build from a
  fresh clone
  (check: test -f .github/workflows/ci.yml && test -f .github/workflows/release.yml && test -f VERSION && python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/ci.yml .github/workflows/release.yml && go build -o /tmp/opencode/oe-dev ./cmd/openemergence && /tmp/opencode/oe-dev --version | grep -qxF "$(cat VERSION)" && rm -rf /tmp/opencode/fresh-oe && git clone -q . /tmp/opencode/fresh-oe && go build -C /tmp/opencode/fresh-oe ./...)
- [x] M2a Headless `run` steps the world: `run --seed/--ticks` drives the stub brain at event ticks
  only, villagers move along paths avoiding water and trees, feed lines carry short reasons; the
  run ends with `survivors: 10` and `state: <hex>`
  (check: go build -o /tmp/opencode/oe-m2a ./cmd/openemergence && /tmp/opencode/oe-m2a run --seed 1 --ticks 600 | grep -q "^survivors: 10$")
- [x] tool: `tools/oe-probe` — the serve-probe job sessions keep doing by hand (start serve, fixed
  `sleep 2`, curl endpoints, python-parse the JSON, kill the pid; loop-counted: curl 11 calls/3
  sessions, sleep 8/5, python3 import 10/4): a small script `tools/oe-probe BIN [args...] --
  ASSERTIONS.sh` that starts BIN, polls the port until it accepts connections (no guessed sleeps),
  exports `OE_PROBE_URL`/`OE_PROBE_LOG`/`OE_PROBE_PID`, runs ASSERTIONS.sh with sh, kills BIN
  (SIGTERM, the Ctrl+C proxy) and exits 0 only when the assertions exit 0; usage recorded in
  TOOLS.md. M3a/M3b/M4a/M5a/M5b and the `[ux]` plays then use it instead of hand-rolled
  serve+sleep+curl. `openloop play` drives terminal UIs only, so it does not do this job.
  (check: printf 'head -1 "$OE_PROBE_LOG" | grep -q "^seed 1$"\ncurl -sf "$OE_PROBE_URL/api/state" | grep -q villagers\n' >/tmp/opencode/oe-probe-ok.sh && printf 'head -1 "$OE_PROBE_LOG" | grep -q "^seed 999$"\n' >/tmp/opencode/oe-probe-bad.sh && go build -o /tmp/opencode/oe-probe-bin ./cmd/openemergence && tools/oe-probe /tmp/opencode/oe-probe-bin serve --seed 1 --port 8940 -- /tmp/opencode/oe-probe-ok.sh && ! tools/oe-probe /tmp/opencode/oe-probe-bin serve --seed 1 --port 8941 -- /tmp/opencode/oe-probe-bad.sh)
- [x] M2b Needs and survival (GOAL.md L24 as `Needs*` unit tests): hunger +1/tick, energy −1 awake /
  +3 asleep, health −1 above hunger 90 or below energy 10 else +1 to 100, death at 0 leaves a
  grave; start 20/80/100; `run --seed 1 --ticks 3000` keeps all 10 alive
  (check: go test ./internal/sim -run Needs -count=1 && go build -o /tmp/opencode/oe-m2b ./cmd/openemergence && /tmp/opencode/oe-m2b run --seed 1 --ticks 3000 | grep -q "^survivors: 10$")
- [x] M2c Food and the land (GOAL.md L25–26 as `Food*` unit tests): 20 bushes holding 5 berries
  regrowing 1/36 ticks, 16-tile field ripening 288 ticks → 2 food, eating −30 hunger, carry cap 10,
  the eight actions, the engine refuses impossible ones, 10 seeded names + personalities;
  `run --seed 1 --ticks 10000` keeps all 10 alive
  (check: go test ./internal/sim -run Food -count=1 && go build -o /tmp/opencode/oe-m2c ./cmd/openemergence && /tmp/opencode/oe-m2c run --seed 1 --ticks 10000 | grep -q "^survivors: 10$")
- [ ] M2 Headless world survives — completes M2: `run --metrics FILE` reports per game day the
  population, the food stored and the count of each action; the stub is deterministic from the seed
  (same seed twice → identical state hash) and gives short reasons like a model
  (check: sh checks/M2.sh)
- [ ] M3a One file, one page: `web/` (index.html + app.js) embedded via `embed` and served by the
  single binary; PixiJS v8 prebuilt file + MIT licence committed under `web/vendor/` from the
  REFERENCES.md URLs; `GET /api/state` serves tiles + villagers JSON; no CDN, no bundler, no Node
  toolchain at runtime
  (check: go build -o /tmp/opencode/oe-m3a ./cmd/openemergence && test -f web/vendor/pixi.min.js && test -f web/vendor/LICENSE && (/tmp/opencode/oe-m3a serve --seed 1 --port 8903 >/tmp/opencode/oe-m3a.log 2>&1 & echo $! >/tmp/opencode/oe-m3a.pid) && sleep 2 && curl -sf http://localhost:8903/ | grep -qi canvas && curl -sf http://localhost:8903/app.js | grep -q PIXI && [ "$(curl -sf http://localhost:8903/vendor/pixi.min.js | wc -c)" -gt 100000 ] && curl -sf http://localhost:8903/api/state | grep -q villagers && ! grep -qE "(src|href)=\"https?://" web/index.html && kill "$(cat /tmp/opencode/oe-m3a.pid)")
- [ ] M3b The map and villagers on screen: the 64×64 tile map drawn with PixiJS as simple coloured
  shapes (grass, trees, water, berry bushes, farm field), villagers as coloured circles with their
  names above, moving smoothly between tiles, the page polling `/api/state`
  (check: go build -o /tmp/opencode/oe-m3b ./cmd/openemergence && (/tmp/opencode/oe-m3b serve --seed 1 --port 8904 >/tmp/opencode/oe-m3b.log 2>&1 & echo $! >/tmp/opencode/oe-m3b.pid) && sleep 2 && curl -sf http://localhost:8904/app.js | grep -q Graphics && curl -sf http://localhost:8904/app.js | grep -q Text && curl -sf http://localhost:8904/app.js | grep -q "api/state" && python3 -c "import json,urllib.request,time; a=json.load(urllib.request.urlopen('http://localhost:8904/api/state')); time.sleep(1.2); b=json.load(urllib.request.urlopen('http://localhost:8904/api/state')); assert len(a['tiles'])==4096 and len(a['villagers'])==10 and (a['tick']!=b['tick'] or a['villagers'][0]['x']!=b['villagers'][0]['x'])" && kill "$(cat /tmp/opencode/oe-m3b.pid)")
- [ ] M3 Map and villagers render — MVP, completes M3: the side panel shows the day and the time of
  day, a Pause/Play button and a speed selector (1×, 4×, 16×); the server runs 2 ticks per second at
  1×; over a day the villagers walk, gather, eat, sleep at night and talk when they meet
  (check: sh checks/M3.sh)
- [ ] [ux] First real play (right after M3, the first milestone that gives a person something to use
  as intended): a tester, blind to the author's notes, serves `--seed 1` and runs the product like a
  person — in a real browser if one is available, otherwise driving the page exactly as a browser
  would (every asset it loads, its polling and its controls) against the live server — watches a
  full game day of villagers walking, gathering, eating, sleeping at night and talking, uses
  Pause/Play and the speed selector, and reports whether this is what a person expects from a
  village simulation, listing what feels wrong (no check: the play is the check)
- [ ] M4a Event feed and selection: the side panel's feed shows the latest decisions with their
  reasons ("Mira: gather berries (hungry)"); clicking a villager selects it and the panel shows its
  name, its current action and what it carries
  (check: go build -o /tmp/opencode/oe-m4a ./cmd/openemergence && (/tmp/opencode/oe-m4a serve --seed 1 --port 8905 >/tmp/opencode/oe-m4a.log 2>&1 & echo $! >/tmp/opencode/oe-m4a.pid) && sleep 5 && curl -sf http://localhost:8905/api/state | python3 -c "import json,sys; d=json.load(sys.stdin); assert d['feed'] and all('(' in e and ')' in e for e in d['feed']); assert all('reason' in x and 'action' in x for v in d['villagers'] for x in v['last'])" && curl -sf http://localhost:8905/app.js | grep -q click && kill "$(cat /tmp/opencode/oe-m4a.pid)")
- [ ] M4 Villager panel details — completes M4: the selected villager shows hunger/energy/health as
  bars, what it carries, its current action and its last 10 decisions with the reason it gave; needs
  visibly change over time (after ≥1 game day a selected villager's bars differ from 20/80/100)
  (check: sh checks/M4.sh)
- [ ] M5a Rain: `World.Rain()` god action, `--rain-at TICK` on `run`, a Rain button + `/api/rain`
  on the page, rain drawn on the map, and field crops ripen in 144 ticks while it rains vs 288 dry
  (`Rain*` unit tests)
  (check: go test ./internal/sim -run Rain -count=1 && go build -o /tmp/opencode/oe-m5a ./cmd/openemergence && (/tmp/opencode/oe-m5a serve --seed 1 --port 8906 >/tmp/opencode/oe-m5a.log 2>&1 & echo $! >/tmp/opencode/oe-m5a.pid) && sleep 2 && curl -sf -X POST http://localhost:8906/api/rain >/dev/null && curl -sf http://localhost:8906/api/state | python3 -c "import json,sys; assert json.load(sys.stdin)['rain']" && curl -sf http://localhost:8906/app.js | grep -qi rain && kill "$(cat /tmp/opencode/oe-m5a.pid)")
- [ ] M5b Save and load: the Save button writes the world to a JSON file (seed, tick, decisions, god
  actions) and shows the file's path in the panel; `serve --load FILE` continues that world where it
  stopped; `run --save FILE` writes a save
  (check: go build -o /tmp/opencode/oe-m5b ./cmd/openemergence && (/tmp/opencode/oe-m5b serve --seed 5 --port 8907 >/tmp/opencode/oe-m5b.log 2>&1 & echo $! >/tmp/opencode/oe-m5b.pid) && sleep 3 && curl -sf -X POST http://localhost:8907/api/save | python3 -c "import json,sys; open('/tmp/opencode/oe-m5b-path','w').write(json.load(sys.stdin)['path'])" && test -s "$(cat /tmp/opencode/oe-m5b-path)" && python3 -c "import json; d=json.load(open('$(cat /tmp/opencode/oe-m5b-path)')); assert d['seed']==5 and d['tick']>0" && kill "$(cat /tmp/opencode/oe-m5b.pid)" && sleep 1 && (/tmp/opencode/oe-m5b serve --load "$(cat /tmp/opencode/oe-m5b-path)" --port 8908 >/tmp/opencode/oe-m5b2.log 2>&1 & echo $! >/tmp/opencode/oe-m5b2.pid) && sleep 2 && curl -sf http://localhost:8908/api/state | python3 -c "import json,sys; d=json.load(sys.stdin); assert d['seed']==5 and d['tick']>0" && kill "$(cat /tmp/opencode/oe-m5b2.pid)")
- [ ] M5 Rain and save controls — completes M5: rain shows on the map and crops on the field grow
  twice as fast while it lasts (288→144 ticks); Save/--load round-trips; headless outcome 3: with
  `--rain-at 0` the run harvests more crops than the same run without rain
  (check: sh checks/M5.sh)
- [ ] M6 Saves replay exactly: `replay SAVE` prints the run's state hash plus `replay ok`; a save
  whose state differs prints the first tick where it differs; the save holds the seed, every
  decision with its tick and every god action with its tick, so the state hash covers every
  villager's needs, position and inventory and every bush and field
  (check: sh checks/M6.sh)
- [ ] [ux] A full session as a person (after the M4–M6 group): a tester, blind to the author's
  notes, plays a whole session — watches the village, selects a villager and reads its bars and
  last decisions, presses Rain and watches the field grow faster, presses Save and notes the path
  shown, stops the server and continues the world with `serve --load` — and reports whether the
  experience matches what a person expects from this kind of game, listing what feels wrong
  (no check: the play is the check)
- [ ] M7a The model client: `--llm URL --model NAME` (base URL ending `/v1`) speaks OpenAI chat
  completions — system message (world rules + allowed actions), user message (name, personality,
  needs, inventory, nearby tiles/villagers, time, last decisions), `response_format` JSON schema,
  reply `{"action","target","say","reason"}` applied to the world — tested against an httptest fake
  OpenAI server, never a real model
  (check: go test ./internal/llm -count=1)
- [ ] M7 Model works, breaks safe — completes M7: an unreachable server, a timeout, invalid JSON or
  a disallowed action triggers the fallback (eat if hungry and carrying food, else sleep if night or
  energy below 20, else idle), the feed says so and the world never stops; the feed and the
  selected-villager panel show the model's stated reasons; a save from a model run replays without
  calling the model
  (check: sh checks/M7.sh)
- [ ] [ux] Model-driven play (after the M7 group): a tester, blind to the author's notes, runs the
  product against a local fake OpenAI-compatible server and then against a dead one, watching
  villagers act on the model's replies with stated reasons in the feed and panel, and the safe
  fallback take over without the world ever stopping; reports whether that is the experience a
  person expects, listing what feels wrong (no check: the play is the check)
- [ ] M8 CI, Docker and docs — completes M8: `ci.yml` gains the headless outcome-2 and outcome-4
  replay steps; a Dockerfile builds and runs `openemergence serve`; the README documents how to run
  it, the page's controls, pointing at llama-server, the headless commands and the game rules, plus
  a TRY-IT.md quickstart; `git status` stays clean after runs (build output, binaries, saves and
  metrics never committed)
  (check: sh checks/M8.sh)
- [ ] [devops] Release prep: README covers every user-facing feature of GOAL.md, CHANGELOG.md has
  this goal's section for a version newer than the last release, ARCHITECTURE.md and TRY-IT.md match
  the code (check: grep -q "^## $(cat VERSION)" CHANGELOG.md)
- [ ] M9 [ux] Release play: a fresh tester, blind to the author's notes, installs the product the
  way the README says and uses it like a first-time person (plays it), and judges whether it is what
  such a person expects (no check: the play is the check)
