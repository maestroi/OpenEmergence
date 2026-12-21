# PLAN — OpenEmergence goal 4, "a working village"

## How to read this ladder

- Order: **walking skeleton first** (`M1a` — the thinnest path through every ARCHITECTURE.md module
  from input to what the user sees: `cmd` → `sim` new world (20 villagers, one storehouse with 20
  food + 10 wood) → `llm` stub → `run` metrics/survivors and `serve` → `web` village panel), **then
  the MVP** (`M1` — the village sustains itself for 30 game days on the stub), **then deepen**
  (M2…M7, milestone by milestone), **polish and exact conformance last** (M8 + release prep), and
  the final **M9 release play**. The walking skeleton and the MVP are ACCEPTANCE.md's first
  milestones, not work before them — `M1a` is the skeleton rung and `M1` *is* the MVP that completes
  ACCEPTANCE M1; there is no throwaway pre-M1a work.
- An item carries the label of the ACCEPTANCE.md milestone it delivers (`M4` completes ACCEPTANCE
  M4); a step on the way that a later item completes carries the milestone plus a letter (`M1a`,
  `M1b`, `M1c`, `M1d`, then the `M1` that completes it). The final release play is its own
  milestone `M9`, numbered after the last ACCEPTANCE milestone (`M8`). Items are never numbered in
  plan order. Checks and devops items carry no M label.
- Each item is one thing a person can see or run, about an hour of work; a session works on it until
  its `(check: ...)` passes and may take several sessions. Never slice a milestone into internal
  steps nobody can see. Small `- [ ] fix: ...` items are added only for one failing or weak check
  after a milestone closed; none are planned up front.
- Checks are headless and need no human action: artifacts (logs, saves, metrics, clones) go under
  `/tmp/opencode`, never in the repo; each yardstick script's text report goes to
  `$(git rev-parse --git-dir)/openloop-evidence/G4M<m>.txt`. No check pushes a tag, merges a PR or
  publishes a release (Rulings below). An item's check tests only what that item adds — it never
  re-runs another item's check or an earlier goal's yardstick; the DONE gate re-runs everything.
- `[ux]` comes after each group of milestones once a person can really use the product: after M3
  (the first milestone that gives a person something to use as intended — the village page with
  panels, buildings and speech; M1–M2 are headless, so no `[ux]` after them), after the M4–M5 group
  (villager list and children), after the M6–M7 group (the model-steered village with visible
  reasons and costs). The last group (M8 + release prep) takes its user check in the final `M9`
  release play — a separate `[ux]` there would do the same work.
- A `[ux]` item is a real play by a tester **blind to the author's notes** who runs the real product
  like a user and reports; the play is the check, so those items carry no `(check: ...)`.

## Contracts the checks rely on

The checks below pin these observable shapes; internals may vary, these may not. Contract changes
update ARCHITECTURE.md in the same increment (LESSONS).

- CLI: same commands and flags as goal 3 (`run`, `serve`, `replay`, `--seed`, `--ticks`,
  `--metrics`, `--resume`, `--llm-*`, `--day`, `--autosave`). No new flags. `run` keeps goal 3's
  output (`seed N`, feed lines, `survivors: N`, `state: <hex>`); `--version` prints the root
  `VERSION` manifest (bumped to `0.4.0` in M8).
- New world (M1a, GOAL "How a person uses it"): 20 villagers (`--villagers 20` default for the
  stock world — goal 3's `--villagers N` knob stays, default now 20), one storehouse beside the
  field holding 20 food + 10 wood, no houses; villagers start with no job, outside sleepers.
  Terrain gains 2–4 rock outcrops of 6–20 rock tiles (rock tile: 10 stone, then grass); trees
  become stumps that regrow after 2 game days.
- New actions join `ActionNames` (sim unit tests pin the GOAL numbers): `chop` (4 ticks → 2 wood,
  tree → stump), `quarry` (6 ticks → 1 stone), `fish` (6 ticks → 1 fish from a grass tile next to
  water; 4 within 5 tiles of a fishing hut), `deposit` (carry → adjacent storehouse; refused when
  the village capacity — the sum of its storehouses, 100 each — is full), `take` (up to 10),
  `propose` (building type + tile), `deliver` (carry → site), `build` (1 work/tick). Carry cap 10
  of any kind. Routine eating takes food from a storehouse when a villager is next to it and
  carries none.
- Buildings: house (10 wood, 4 stone, 12 work; sleeps 4; bed restores 4 energy/tick), storehouse
  (15/6/20; +100 capacity), fishing hut (8/0/10), farm plot (4/0/6; 8 more field tiles); 2×2
  (farm plot 4×2) on grass, not touching water/trees/rock/buildings, nearest tile ≤12 from a
  storehouse; at most 2 open sites; a refusal carries a reason; new house beds go to sleep-outside
  villagers, families first.
- Jobs: `woodcutter`, `quarrier`, `fisher`, `farmer`, `builder`, `hauler`, `none`; named in the
  day plan, changeable daily; the model's user message carries the village state (stock, open sites
  and what they need, population, sleeping-outside count, job counts); the stub chooses by need —
  on days with <2 days of food in storehouse, more villagers fish+farm than on days >5.
- Births: two adults each scoring the other ≥50, sharing a house with a free bed, storehouse ≥2
  food per villager → a child (once per 3 game days per house); the child has a seed name and
  personality, eats, never works, becomes an adult with a job after 4 game days; population cap 60;
  no aging deaths.
- Metrics (`run --metrics FILE`): goal 3's `{terrain, days[], sources, classes, asks}` plus, per
  day row: `births`, `deaths:[{name,cause}]`, `stock:{food,wood,stone,fish}`,
  `buildings:{house,storehouse,fishing_hut,farm_plot,open_sites}`, `jobs:{woodcutter,quarrier,
  fisher,farmer,builder,hauler,none}`; ask budget `asks.per_day ≤ 10` per villager-day in the
  outcome-1 run (GOAL outcome 5).
- `GET /api/state`: goal 3's shape plus top-level `village:{food,wood,stone,fish,population,births,
  deaths,sleeping_outside,sites:[{kind,x,y,progress,need}]}` and `buildings:[{kind,x,y,done}]`;
  per villager `job` (string), `is_child` (bool), `home` (building index or null), `family`
  (names). `POST /api/save`, pause/play/speed/rain unchanged; everything new rides the save, the
  metrics and the state hash, so replay stays exact (`replay ok` / tampered save exits 1).
- Feed lines: `Mira proposes a house by the river — the Kiran family sleeps outside (model)`,
  `house finished`, `Ana and Oskar have a child: Lio`, `Tomas died: starved`, refusals with
  reasons; proposals and births print with their source mark like every other line.
- Page: `#village-panel` shows `food 34 · wood 12 · stone 5 · fish 3`, population with births and
  deaths so far, and open sites with progress; `#villager-list` one row per villager (name, job,
  current action, hunger/energy/health bars) with row ids `vrow-<villagerId>` — clicking a row
  selects that villager like a map tap; desktop always visible, phone a tab under the map in
  `#tabs`; buildings draw with atlas sprites (`house`, `storehouse`, `fishing_hut`, `farm_plot`)
  and their name, sites with the matching `_site` sprite + progress bar, children with `child_*`,
  speech in the atlas `bubble` over the head for 3 s; the selected villager's panel shows job,
  home (or `sleeps outside`) and family. All drawn from `web/art/atlas.json` — no new art, no
  drawn shapes (GOAL constraint).
- Test names pinned by literal gates (yardsticks gate on the literal names; rung checks use
  `go test <pkg> -run <Name> -count=1 -v | grep -q '^--- PASS'` — the `^--- PASS` guard fails on
  an empty test set, LESSONS' recorded false green): sim `TestVillageWorld`,
  `TestVillageResources`, `TestBuildings`, `TestBirths`, `TestJobsByNeed`; cmd
  `TestBadProposals` (fake OpenAI server), `TestVillageAskBudget`.
- Tests never call a real model (GOAL constraint): fake OpenAI-compatible servers only — Go
  httptest in-process, small python http servers under `/tmp/opencode` for yardsticks.
- Page proof tooling on this box (verified 2026-12-21): `tools/oe-probe BIN [args...] -- ASSERT.sh`
  (serve + assertions + SIGTERM; exports `OE_PROBE_URL`; assertions run with `sh`),
  `node tools/oe-mapshot web/app.js <state.json> [--click id] [--width px] [--height px]` — runs
  the real `web/app.js` through a PIXI/DOM shim against a fixed `/api/state` and prints a JSON
  summary with `sprites` (atlas label → draw count), `texts` (id → textContent), `fillTexts`,
  `posts`; playwright-core at `/tmp/opencode/uitest` against
  `/home/openloop/.cache/ms-playwright/chromium-1260/chrome-linux64/chrome` and
  `chrome-headless-shell`; `python3`+yaml, `jq`, `node` present. Page fixtures are fixed
  `/api/state` payloads committed under `checks/fixtures/` (test data — not saves or metrics).
  Stopping `serve` is proxied by oe-probe's SIGTERM. Port 8080 is the OpenLoop harness — use
  8961+.

## Rulings

- **Tags, releases and merges are human acts** and wait for this goal to be met. GOAL "Done means"
  "A release on tag `v0.4.0`: the linux x86_64 binary on GitHub Releases with the CHANGELOG section
  as notes" and ACCEPTANCE M8's release clause are rewritten to a **local proof**: the release
  workflow exists and parses, its steps are reproduced locally (tag-vs-VERSION gate, `GOOS=linux`
  build, CHANGELOG-notes extraction), a local build with the manifest's version prints it, and
  CHANGELOG has the `## 0.4.0` section (M8 bumps `VERSION` 0.3.0 → 0.4.0 and writes that section).
  No check pushes a tag, merges a PR or publishes a release. CHECKS.md holds no tag/release/merge
  gate today (goal 3 proved locally), so nothing needs retiring.
- **Goal 4's yardsticks are `checks/G4M1.sh`…`checks/G4M8.sh`** — new names, because goal 3's
  `checks/G3M1..M8.sh` and goal 2's `checks/M1..M8.sh` + `checks/donegate.sh` are the ground truth
  goal 4 must keep passing (GOAL outcome 6, ACCEPTANCE M8). Reports go to
  `openloop-evidence/G4M<m>.txt` so earlier evidence is not clobbered. The `G4` prefix also keeps
  ci.yml's done-gate assertion green — never write the literal `checks/M` into ci.yml.
- **M1a is the walking skeleton, M1 the MVP** — ACCEPTANCE's first milestones, delivered in order,
  no pre-work. The first `[ux]` follows M3 because M1–M2 are headless-only.
- **The M7.sh committed-file gate is aligned with the merged product** (fix item 2026-12-21): the
  human merge of PR #5 (5463806) brought the GOAL-mandated atlas `web/art/*.png` (+ `atlas.json`,
  loaded at runtime by `web/app.js` via `art.js`) and the docs screenshots
  `docs/{village,spectator}/*.png` the docs READMEs embed; the old `\.png$` scan over `git ls-files`
  (line 55) had failed on every commit since. The gate now allows tracked PNGs only under `web/art/`
  and `docs/`; stray binaries, saves, metrics files and any other committed PNG still die. The
  census/page asserts were re-recorded against the merged palette in the same surface (8b7c03e:
  night-blend censuses M1/M3, camera-mapped `__nameBoxes`, inspector-open probes M2/G3M4/G3M6).
- **Births split M1d/M5 on purpose**: ACCEPTANCE M1 needs population ≥25 from 20, so the GOAL
  birth rules (scores, house bed, food threshold, cooldown, cap) land in M1d; M5 adds the visible
  lifecycle — child sprite, eats-but-never-works, adult after 4 game days, bed assignment families
  first, `sleeps outside`, the 60 cap pinned, death causes in the feed. Each rung stays visible;
  neither item re-runs the other's check.
- **The manifest of record is the root `VERSION` file** — source for `--version`, the release
  workflow and the CHANGELOG section; bumped to `0.4.0` in M8.
- **A real headless browser exists** on this box, so page milestones are proven by headless proxies
  (served `/api/state`, `oe-mapshot` sprite/text summaries, playwright geometry) and the `[ux]`
  items are the real blind plays — for M3/M4 the proxy check stands in for the person and the
  `[ux]` item after it is the real check.

## The ladder

- [x] [devops] Delivery plumbing for goal 4 — CI on push + pull_request keeps running `./verify.sh`
  (gofmt/vet/build/test) plus goal 3's yardsticks and will carry goal 4's outcome gates in M8;
  release.yml publishes the linux x86_64 binary on a `v*` tag matching `VERSION` with that version's
  CHANGELOG section as notes — proved locally, never by a tag push (Rulings): both workflows parse,
  a `GOOS=linux` build prints the manifest version, and a fresh clone builds and prints it;
  `VERSION` stays the manifest of record (0.3.0 until M8 bumps it to 0.4.0) (check: python3 -c
  "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/ci.yml
  .github/workflows/release.yml && v=$(cat VERSION) && GOOS=linux GOARCH=amd64 go build -trimpath
  -o /tmp/opencode/oe-g4-rel ./cmd/openemergence && /tmp/opencode/oe-g4-rel --version | grep -qxF
  "$v" && rm -f /tmp/opencode/oe-g4-rel && rm -rf /tmp/opencode/oe-g4-clone && git clone -q .
  /tmp/opencode/oe-g4-clone && go build -C /tmp/opencode/oe-g4-clone -o oe
  ./cmd/openemergence && /tmp/opencode/oe-g4-clone/oe --version | grep -qxF "$v" && grep -q tags:
  .github/workflows/release.yml && grep -q action-gh-release
  .github/workflows/release.yml && grep -q pull_request .github/workflows/ci.yml && grep -q
  verify.sh .github/workflows/ci.yml)
- [x] [fix] Rework the page-assertion surface against the merged atlas palette as one whole: the
  committed-file gate in `checks/M7.sh` (the `\.png$` scan over `git ls-files`, line 55) now
  contradicts the GOAL-mandated atlas `web/art/*.png` + `web/art/atlas.json` that PR #5 merged and
  `web/app.js` loads at runtime, so the gate is aligned with the product — the atlas stays tracked
  source art while stray binaries, saves and metrics files stay forbidden — with that ruling
  recorded in the Rulings above, and the census/page asserts re-recorded against the merged palette
  in the same increment: the python census blocks of `checks/M1.sh` and `checks/M3.sh`, the color
  asserts of `checks/M2.sh`, `checks/G3M4.sh`, `checks/G3M6.sh`, `checks/G3M8.sh` where they
  shifted, and the page tests `TestM3PanelHeadless` (`cmd/openemergence/m3_test.go`) and
  `cmd/openemergence/m3b_map_test.go` against `web/app.js`; gate change, census re-record and test
  updates land together so the whole yardstick surface is green at HEAD with the atlas committed
  (check: ./verify.sh && for c in M1 M2 M3 M4 M5 M6 M7 M8 G3M1 G3M2 G3M3 G3M4 G3M5 G3M6 G3M7
  G3M8; do sh checks/$c.sh || exit 1; done)
- [x] [checks] The yardstick before the work: write `checks/G4M1.sh`…`checks/G4M8.sh`, one small
  script per goal-4 ACCEPTANCE milestone, each encoding that milestone's acceptance headlessly
  (fake OpenAI-compatible servers — never a real model; `tools/oe-probe` and `tools/oe-mapshot` for
  page jobs; no human action; artifacts under `/tmp/opencode`; reports to
  `$(git rev-parse --git-dir)/openloop-evidence/G4M<m>.txt`); all 8 are red on the current tree
  (goal 4's features do not exist yet) — record the seen failures in NOTES.md; document them in
  CHECKS.md beside goal 3's yardsticks, which stay green (GOAL outcome 6); goal 3's checks and
  ci.yml's gates are untouched; nothing tests PLAN.md or the loop's own files (check: for i in 1 2
  3 4 5 6 7 8; do test -f checks/G4M$i.sh && sh -n checks/G4M$i.sh || exit 1; done)
- [x] M1a-i Walking skeleton, sim leg — the stock world starts with 20 villagers and one
  storehouse beside the field holding 20 food + 10 wood, no houses (`NewWorld` setup via
  `placeStorehouse` in `internal/sim/village.go`), pinned by `TestVillageWorld` in
  `internal/sim/village_test.go` (check: go test ./internal/sim -run TestVillageWorld -count=1)
- [ ] M1a-ii Walking skeleton, headless-run leg — `run --seed 1 --ticks 144 --metrics` exits 0
  with a `survivors:` line and a day-0 row of population 20, so a user can see the village world
  run end to end (check: go build -o /tmp/opencode/oe-g4 ./cmd/openemergence &&
  /tmp/opencode/oe-g4 run --seed 1 --ticks 144 --metrics /tmp/opencode/g4-m1a.json | grep -q
  "^survivors:" && jq -e '.days[0].population == 20' /tmp/opencode/g4-m1a.json >/dev/null)
- [ ] M1a-iii Walking skeleton, served leg — `serve --seed 1` serves the page whose `/api/state`
  carries the `village` block (food 20 / wood 10) and 20 villagers, so the village panel (M3) has
  its data; the jq filter is the parenthesised assertion CHECKS.md records as intended (the old
  unparenthesised one errors on any product) (check: go build -o /tmp/opencode/oe-g4
  ./cmd/openemergence && printf '%s\n' 'curl -s -X POST "$OE_PROBE_URL/api/pause" >/dev/null;
  curl -s "$OE_PROBE_URL/api/state" | jq -e "(.villagers | length == 20) and (.village.food == 20
  and .village.wood == 10)"' > /tmp/opencode/g4-m1a-assert.sh && tools/oe-probe /tmp/opencode/oe-g4
  serve --seed 1 --port 8961 -- /tmp/opencode/g4-m1a-assert.sh)
- [ ] M1b Resources and the storehouse: `chop` (4 ticks → 2 wood, tree → stump regrowing after 2
  game days), `quarry` (6 ticks → 1 stone, rock tile 10 stone → grass), `fish` (6 ticks → 1 fish;
  4 within 5 tiles of a fishing hut), `deposit`/`take` with the 100-per-storehouse village capacity
  and a refused over-full deposit, carry cap 10, routine eating taking food from a storehouse when
  next to it and carrying none — every number pinned by `TestVillageResources`, and a stub run's
  feed and day rows show the new actions and the stock moving (check: go build -o
  /tmp/opencode/oe-g4 ./cmd/openemergence && /tmp/opencode/oe-g4 run --seed 1 --ticks 1440
  --metrics /tmp/opencode/g4-m1b.json > /tmp/opencode/g4-m1b.log 2>&1 && grep -qE ":
  (chop|quarry|fish|deposit)" /tmp/opencode/g4-m1b.log && jq -e '[.days[].actions] | (map(.fish//0)
  | add) > 0 and (map(.deposit//0) | add) > 0' /tmp/opencode/g4-m1b.json >/dev/null && go test
  ./internal/sim -run TestVillageResources -count=1 -v | grep -q '^--- PASS')
- [ ] M1c Buildings: `propose` opens a site under the placement rules (grass, not touching
  water/trees/rock/buildings, ≤12 tiles from a storehouse, ≤2 open sites) or is refused with a
  reason; builders `deliver` materials and `build` 1 work/tick; the four buildings with GOAL's
  costs and effects (beds to sleep-outside villagers, families first; storehouse +100; hut fishing
  radius; farm plot 8 more field tiles) — costs, rules and the site cap pinned by `TestBuildings`;
  a stub run proposes, completes a house and prints `house finished` in the feed (check: go build -o
  /tmp/opencode/oe-g4 ./cmd/openemergence && /tmp/opencode/oe-g4 run --seed 1 --ticks 2880
  --metrics /tmp/opencode/g4-m1c.json > /tmp/opencode/g4-m1c.log 2>&1 && grep -q "finished"
  /tmp/opencode/g4-m1c.log && jq -e '[.days[].buildings.house] | max >= 1'
  /tmp/opencode/g4-m1c.json >/dev/null && go test ./internal/sim -run TestBuildings -count=1 -v |
  grep -q '^--- PASS')
- [ ] M1d Births: the GOAL rules — two adults each scoring the other ≥50, sharing a house with a
  free bed, storehouse ≥2 food per villager, once per 3 game days per house → a child with a seed
  name and personality that eats, never works, and becomes an adult with a job after 4 game days;
  population cap 60 — pinned by `TestBirths`; a long stub run's day rows show `births > 0` and the
  feed prints `have a child` lines (check: go build -o /tmp/opencode/oe-g4 ./cmd/openemergence &&
  /tmp/opencode/oe-g4 run --seed 1 --ticks 4320 --metrics /tmp/opencode/g4-m1d.json >
  /tmp/opencode/g4-m1d.log 2>&1 && grep -q "have a child" /tmp/opencode/g4-m1d.log && jq -e
  '[.days[].births] | add > 0' /tmp/opencode/g4-m1d.json >/dev/null && go test ./internal/sim -run
  TestBirths -count=1 -v | grep -q '^--- PASS')
- [ ] M1 Village sustains itself — completes M1 (the MVP): `openemergence run --seed 1 --ticks
  4320 --metrics m.json` (stub, 30 game days) ends with nobody starved, ≥3 houses built, population
  ≥25 from 20 and prints `survivors: N`; m.json reports per game day the population, births, deaths
  with cause, storehouse stock, buildings and villagers per job (check: sh checks/G4M1.sh)
- [ ] M2 Jobs shift with need: villagers name their job in the day plan (`woodcutter`, `quarrier`,
  `fisher`, `farmer`, `builder`, `hauler`, `none`), the model's user message carries the village
  state (stock, sites and their needs, population, sleeping-outside count, job counts), and the
  stub chooses by need — in the M1 run every job is held by someone on some day, and on days with
  <2 days of food in storehouse more villagers fish+farm than on days >5 (check: sh
  checks/G4M2.sh)
- [ ] M3a Village panel and feed: `#village-panel` reads `food 34 · wood 12 · stone 5 · fish 3`,
  the population with births and deaths so far, and the open sites with their progress; the feed
  shows `Mira proposes a house by the river — the Kiran family sleeps outside (model)`,
  `house finished`, `Ana and Oskar have a child: Lio`, `Tomas died: starved` — proved headlessly by
  running the real `web/app.js` against a fixed state fixture (check: node tools/oe-mapshot
  web/app.js checks/fixtures/g4-m3a.json | jq -e '(.texts["village-panel"] | test("food [0-9]+ ·
  wood [0-9]+ · stone [0-9]+ · fish [0-9]+")) and (.texts["village-panel"] | test("(?i)births"))
  and (.texts["feed"] | test("proposes")))
- [ ] M3b Map: buildings, sites and speech — buildings draw with their atlas sprites
  (`house`, `storehouse`, `fishing_hut`, `farm_plot`) and their name, a construction site uses the
  matching `_site` sprite with a progress bar, children draw `child_*`, and a villager's line shows
  over its head for 3 s in the atlas `bubble`, pixel-art look untouched — proved by the mapshot
  sprite census against the fixture (check: node tools/oe-mapshot web/app.js
  checks/fixtures/g4-m3b.json | jq -e '.sprites.house >= 1 and .sprites.house_site >= 1 and
  .sprites.bubble >= 1 and (.fillTexts | tostring | test("(?i)house"))')
- [ ] M3 Village panels on map — completes M3: panel text, atlas building/site sprites with names
  and progress, speech bubbles and the feed lines all hold together on the served page (check: sh
  checks/G4M3.sh)
- [ ] [ux] First real play (right after M3, the first milestone that gives a person something to use
  as intended): a tester, blind to the author's notes, serves `--seed 1` and runs the product like
  a person in the real browser — watches the village panel's stock and sites, buildings appearing
  with their names, proposal and birth lines in the feed with reasons, speech bubbles over
  villagers' heads — and reports whether this is what a person expects from a village simulation,
  listing what feels wrong (no check: the play is the check)
- [ ] M4 Villager list rows: every villager one row — name, job, current action, small hunger /
  energy / health bars — with row ids `vrow-<villagerId>`; clicking a row selects that villager
  exactly like a map tap; desktop always visible, phone a tab under the map in `#tabs` beside the
  feed — proved headlessly at desktop and 390×844 widths, including the row click (check: node
  tools/oe-mapshot web/app.js checks/fixtures/g4-m4.json | jq -e '.texts["villager-list"] !=
  null' && node tools/oe-mapshot web/app.js checks/fixtures/g4-m4.json --width 390 --height 844
  --click vrow-2 | jq -e '(.texts["tabs"] | test("Villagers")) and (.texts["sel"] | test(".")))'
- [ ] M5 Children are born: the visible lifecycle on top of M1d — child sprites on the map and in
  the list, a child eats and never works and becomes an adult with a job after 4 game days, new
  house beds go to sleep-outside villagers families first and the rest `sleeps outside`, the 60
  cap pinned, and the feed's `have a child` / `died: starved` lines — a long stub run's m.json
  shows `births > 0` and no death cause `old age` (check: sh checks/G4M5.sh)
- [ ] [ux] A village with a list and children (after the M4–M5 group): a tester, blind to the
  author's notes, serves `--seed 1` at 16×, selects villagers from the list and from the map,
  reads their job and needs bars, watches children arrive and grow and houses fill with beds — and
  reports whether the village reads as a living community a person can follow, listing what feels
  wrong (no check: the play is the check)
- [ ] M6 Bad proposals refused: against a fake OpenAI server proposing on water, in trees, >12
  tiles from a storehouse, without materials, and on top of another site — each refused with a
  reason in the feed, the world keeps running, and at most 2 sites are open at once (`cmd`
  `TestBadProposals` and the yardstick) (check: sh checks/G4M6.sh)
- [ ] M7 Choices and cost visible: against a fake model the panel and feed show each villager's
  chosen job and the reason for each proposal, the selected villager's panel shows its job, its
  home (or `sleeps outside`) and its family, and in the outcome-1 run villagers ask at most 10
  times per villager per game day on average (`TestVillageAskBudget` and the yardstick) (check: sh
  checks/G4M7.sh)
- [ ] [ux] The model-steered village (after the M6–M7 group): a tester, blind to the author's
  notes, runs `serve` against an OpenAI-compatible server (their choice of fake or small real
  model), watches the model take jobs and propose buildings with visible reasons, bad proposals
  refused in the feed while the village keeps growing, and the ask budget holding — and reports
  whether the model's steering reads as a person would expect, listing what feels wrong (no check:
  the play is the check)
- [ ] M8 Old goals hold, CI, docs, version — completes M8: goal 3's checks plus outcomes 1, 2, 3
  and 5 run in ci.yml; routine eating/sleeping, auto speed, autosave + `--resume` and exact replay
  (`replay ok`; tampered save exits 1) still hold with everything new riding the save, the metrics
  and the state hash; the map stays 64×64; README covers resources, jobs, the storehouse, building
  costs, families/births and the new panels; `VERSION` is bumped to `0.4.0` with the CHANGELOG's
  `## 0.4.0` section and the release workflow's steps are proven locally (a local build with the
  manifest's version prints it — no tag is pushed) (check: sh checks/G4M8.sh)
- [ ] [devops] Release prep: README covers every user-facing feature of GOAL.md, CHANGELOG.md has
  this goal's section for a version newer than the last release, ARCHITECTURE.md and TRY-IT.md
  match the code (check: v=$(cat VERSION) && grep -q "^## $v" CHANGELOG.md && grep -qi storehouse
  README.md && grep -qi "fishing hut" README.md && grep -qi "farm plot" README.md && grep -qi
  "village panel" README.md && grep -qi "villager list" README.md && grep -qi propose README.md &&
  grep -qi births README.md && grep -qi quarrier README.md && grep -qi storehouse ARCHITECTURE.md
  && grep -qi "village panel" TRY-IT.md)
- [ ] M9 [ux] Release play: a fresh tester, blind to the author's notes, installs the product the
  way the README says and uses it like a first-time person (serves a village, opens the page,
  watches the village grow — panel, list, buildings, births — and plays with rain, speed and
  resume), and judges whether it is what such a person expects (no check: the play is the check)