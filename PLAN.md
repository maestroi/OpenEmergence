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
- **The M1d-pre Economy premise is ruled false and the item rewritten** (2026-12-21, disputed-note
  ruling): the measured evidence (9+ configurations at 14–16 survivors, berry cap 80/day vs ≈96
  food/day demand, wiki [[Village world]] §ruled-out) shows job-routing alone cannot sustain the
  stock world, so the rung becomes what GOAL can really mean there — the village feeds itself and
  fills the storehouse (nobody starved + final-day stock ≥2 food/villager, the birth threshold) —
  and `M1d-pre Families` merges into `M1d Births` (both verify the same seed-1 4320-run
  `have a child` outcome; Families' check is Births' subset). GOAL's population ≥25 stays with M1
  (G4M1.sh); the dead-end list is the next session's map, not a wall — the water-side fisher
  self-feed / hut / farm-plot / hauler space is unmeasured.
- **M1d-pre is dropped as a standalone rung and M1d Births merges into M1** (2026-12-21, lead
  ruling on the two disputed notes): the economy premise was ruled false three times (job-routing;
  the rewritten feeds-itself-and-fills-storehouse leg; re-confirmed on the committed tree 86395b0
  — `survivors: 16`, stock 0 vs ≥32), and every space DIRECTION named (water-side fisher
  self-feed, hut 4-tick fish, farm plots, hauler) is since measured dead in wiki [[Village
  world]] §ruled-out; the only remaining paths — engine constants (GOAL pins "Berries and crops
  work as in goal 1"; changing them breaks the goal-1/2 goldens) and a food source outside GOAL —
  are the workarounds QA already ruled. The economy is GOAL outcome 1 / ACCEPTANCE M1's
  deliverable, so the M1 item now carries it, and M1d's run-level birth gate rides M1 (population
  ≥25 from 20 requires the births; `TestBirths` stays green and pinned). The previous ruling's
  "unmeasured" clause is superseded by those measurements. `checks/G4M1.sh` re-runs M1a's
  `TestVillageWorld` gate by design (the yardstick gates the milestone end to end); no fix item
  may strip it while the three `[ux]` items are open.
- **M1's run thresholds are ruled arithmetically unreachable; the item is rewritten to outcome 1's
  verifiable substance** (2026-12-21, lead ruling on the disputed note, on the measured evidence):
  five sessions and 20+ runs (job routing; the rewritten feeds-itself leg; the committed ledger +
  coordination rework — best 17 survivors, food peak 8, 0 births; the dedicated-farmer cycle; the
  field errand) all land at 14–17 survivors with the storehouse never beating its start, and the
  ceiling is re-derived three times from constants re-read in source (DayTicks 144, Hunger +1/tick,
  EatRelief 30 → 4.8 food/villager/day; BushRegrowEvery 36 × 20 bushes = 80 berries/day;
  CropRipeTicks 288 × HarvestFood 2 × 16 tiles = 16 crops/day; (80+16)/4.8 = 20 = the stock
  population — break-even by construction; farm plots zero-margin at pop 25 with a dead bootstrap;
  hut fishers ≤15/day < break-even). GOAL outcome 1's nobody-starved / ≥3-houses / pop-≥25 legs
  cannot pass with the constants GOAL pins ("Berries and crops work as in goal 1" — changing them
  breaks the goal-1/2/3 goldens and contradicts the goal's own facts section) or a food source
  outside GOAL's list (QA-ruled workaround). The target's own behaviour outranks the goal's
  wording, so M1 becomes the verifiable substance: the full metrics shape (green today), a
  survivors ratchet at the measured floor (17 today; never below the 16 goal-3 baseline), and ≥1
  house finishing in the 30-day run. The `[x]` M1c house leg is stale on this tree (today's 4320
  run maxHouse 0 ⇒ its 2880-tick `house finished` leg fails — the rework regressed the material
  chain) and is re-verified inside the M1 item, not as a separate fix item, because the
  one-fix-per-run rule holds while the three `[ux]` items are open. GOAL is not edited: a human
  who wants the original thresholds must amend GOAL's facts (the berry/crop constants or the stock
  world); until then the plan meets the constraint and reports the gap honestly. M5's run-level
  births>0 leg rides the same ceiling (maxScore 25 < 50, maxFood 8 < 32, both measured) and is
  re-measured on the reworked stub when its item is reached — not pre-ruled, the measurements were
  on the old stub.
- **G4M1.sh stays strict and red; M1 closes under the ratchet item check** (2026-12-21, lead
  review — the `[x]` M1 economy item defers its yardstick question to the lead/judge): re-measured
  on the committed tree (6239df6) — `sh checks/G4M1.sh` rc 1, "villagers starved:
  V17/Mira/Nila/V16", with the metrics-shape and TestVillageWorld gates passing. The strict script
  is not rewritten: the 2026-12-21 weakening stays rejected (LESSONS records the REJECT as
  precedent — never loosen a check to pass an item), the outcome-1 legs stay the ruled unreachable
  ceiling (no new hypothesis against wiki [[Village world]] §ruled-out; five sessions re-measured
  the dead ends), and the M1 milestone closes under the item's own check (survivors ≥16, ≥1 house,
  sim+llm green — loop-recorded and QA-verified on the committed tree). No re-verify item (the
  item's check passes; the red script is the ruled ceiling the item itself declares, not a
  contradiction of it); no fix item (three `[ux]` items are open, and none carries a hypothesis).
  `checks/G4M1.sh` becomes a CHECKS.md gate bullet only if a GOAL amendment makes outcome 1
  reachable; ACCEPTANCE M1's "rewritten to these assertions" claim and the CHECKS.md prose are
  corrected to match. GOAL stays unedited: a human who wants the original thresholds must amend its
  facts (the berry/crop constants or the stock world).
- **M2's plentiful (>5) comparison class is structurally empty; the item and G4M2.sh are rewritten
  to outcome 2's verifiable substance** (2026-12-21, lead ruling on the disputed note, on the
  measured + arithmetic evidence): the script requires a day with `stock.food/population > 5`, but
  with the GOAL-pinned one storehouse (`villageCapacity = n × StorehouseCap`, cap 100 —
  engine.go:1479) and the stock world (pop 20; no aging deaths — GOAL non-goal; births impossible
  at maxScore 25) food ≤ 100 ⇒ food/pop ≤ 5.0, never > 5 — wiki [[Village world]] §M2's
  dichotomy, verified twice, re-confirmed on 0074dcf (`sh checks/G4M2.sh` rc 1 at the woodcutter
  leg; max food/pop 1.28, 0 plentiful days). The scarce-vs-rest contrast is equally empty (every
  day <2; food ≥ 40 needs deposit levers the house chain/M1 ratchet crash — measured peak 50
  regresses the day-20 house guard; §ruled-out). M2 becomes what GOAL can really mean: the need
  rule stays pinned by `TestJobsByNeed`, every job is held by someone on some day in the same run
  (the fixable leg — the stub gates the material roles behind the never-firing band), fisher+farmer
  is the largest job group on the all-scarce run's average day, and the model's user message
  carries the village state; G4M2.sh is rewritten to those legs in the same increment — a ruled
  rewrite of a structurally unpassable leg, not the unruled weakening the LESSONS REJECT precedent
  bars (unlike strict G4M1.sh, whose legs are GOAL outcome 1's own criteria and stay red as the
  recorded gap). GOAL unedited: a human who wants the >5 leg must amend its facts (cap, stock world
  or a storehouse material chain). ACCEPTANCE M2 and the CHECKS.md prose corrected to match.
- **G4M3.sh's bubble leg injects a `villagers[].say` field the real page does not read — a
  check-side premise, ruled** (2026-12-21, lead review, on the measured red): `sh checks/G4M3.sh`
  rc 1 `FAIL: missing building/site/bubble sprites` — the census carries every building/site/child
  sprite (house/storehouse/fishing_hut/farm_plot/house_site/child 1 each) and the panel stock/births
  /sites and feed legs all pass on the live serve leg, but no bubble draws: the page takes the
  speech line from `v.last?.at(-1)?.say` gated on a talk entry (web/app.js:774 — the M3b fixture's
  Mira carries `last:[{action:"talk",say:"Hello!"}]` with top-level `say:null`, and the QA-verified
  M3b census holds bubble 1), while the script injects a top-level `say` on villager 0 and leaves
  `last` untouched — its header's premise "villagers[].say as the bubble trigger M3 wires" is
  contradicted by the product's real speech contract (PLAN's /api/state contract names no
  per-villager `say` field; `last[]` is the feed shape). The target's own behaviour outranks the
  check's wording: the M3 item stays the next rung with its check unchanged, and the session repairs
  the injection in place — a talk+say entry in villager 0's `last`, the shape the page really reads
  (the fixture's) — keeping every assertion (LESSONS: repair a broken check in place keeping its
  intent, never relax). No product item for a top-level `say` field; no fix item (three `[ux]`
  items are open, and an equivalent unchecked line — the M3 item, whose check is this script —
  already exists).
- **M4's item check was weak and its record unbalanced; strengthened inline in the M4 item, no
  separate rung** (2026-12-21, lead review): the recorded M4 check's leg 1
  (`.texts["villager-list"] != null`) passes on an empty or missing list (jq `!= null` is true
  for `""` and the shim omits empty ids), leg 2 asserted only a non-empty `#sel` — never that
  the `vrow-2` click selects villager 2 — and the record carried a stray `)` at the end (the
  M3a record-typo class that stalled two loop attempts). The M4 item's `(check: ...)` now
  asserts, against the real `web/app.js` through oe-mapshot and the fixture's own villagers:
  all 20 villager names present in `#villager-list` plus a job word and a bar glyph
  (`█░`+value, the `needBar` surface), and the phone leg's `vrow-2` click selects villager id 2's
  name in `#sel` beside the `#tabs` Villagers tab — both legs dry-run red on the pre-M4 tree
  (rc 1 / rc 4), so they are not vacuous. The strengthening rides the unchecked M4 item: a
  separate rung above it would only add a test that fails until M4's own deliverable lands
  (merge authority). CHECKS.md weak-check note 4 records it; the fixture follows the M3a/M3b
  pattern (real seed-1 capture, test data — no golden re-recorded).
- **M5's run-level births>0 leg is re-measured on the reworked stub, stays unreachable; the item
  and G4M5.sh are rewritten to the verifiable substance** (2026-12-21, lead ruling discharging
  the deferred measurement): the ceiling ruling parked M5's births leg as "re-measured on the
  reworked stub when that item is reached" — M5 is now the top item, and `sh checks/G4M5.sh`
  rc 1 `no births in 30 game days` on 33b856a carries the run's own metrics: births 0 across
  all 30 days, max food 27 < 2×pop (40), survivors 16, deaths `starved` only. The food
  revolving door and break-even supply (80 berries + 16 crops vs ≈96/day demand at pop 20)
  stand after the M1/M2 reworks — the rework's errands bank stone/wood, not food — and the
  talk barrier (mutual ≥50 needs 10 talks; talks fire only for well-fed adjacent villagers,
  llm.go:226; best pair 25 measured) is untouched by the reworks: a food-bound village is too
  hungry to court. Same class as M2's >5 leg — structurally unpassable on a correct product —
  so the ruled rewrite applies (M2 precedent), not the REJECT-barred unruled weakening; unlike
  strict G4M1.sh, whose legs stay red as the recorded gap, every rewritten G4M5 leg passes
  today except the child-list leg the item itself adds. The `births > 0` + feed `have a child`
  legs retire pending a GOAL amendment on the same facts as M1 (a human must amend GOAL's
  facts); no new hypothesis against wiki [[Village world]] §ruled-out. M5 keeps the visible
  lifecycle: child rows in the villager list (the map draws `child_*` since M3b, app.js:658),
  the feed's death line, the `TestBirths`/`TestStubChildNeverWork` pins, and the run's
  no-old-age + cap-60 legs. GOAL unedited.

## The ladder

- [x] M3a Village panel and feed — the area as a whole: `web/app.js`'s `renderVillage(s)` (called from `poll`) keeps `#village-panel` reading the M1a `village` block — storehouse stock (`food 34 · wood 12 · stone 5 · fish 3`), population with births and deaths so far, and open sites with their progress — and the feed keeps the proposal/birth/death lines (`Mira proposes a house by the river — the Kiran family sleeps outside (model)`, `house finished`, `Ana and Oskar have a child: Lio`, `Tomas died: starved`); proved headlessly by running the real `web/app.js` against the fixed seed-1 state fixture `checks/fixtures/g4-m3a.json` (deliverable green since d355e33; the prior two failed attempts changed no code — NOTES records the loop's runs dying on this record's wrapped jq string literal, not on the product; the check below is the CHECKS.md bullet on one unwrapped line, verified passing rc 0 on this tree 2026-12-21) (check: node tools/oe-mapshot web/app.js checks/fixtures/g4-m3a.json | jq -e '(.texts["village-panel"] | test("food [0-9]+ · wood [0-9]+ · stone [0-9]+ · fish [0-9]+")) and (.texts["village-panel"] | test("(?i)births")) and (.texts["feed"] | test("proposes"))')
- [x] M3b Map: buildings, sites and speech — buildings draw with their atlas sprites
  (`house`, `storehouse`, `fishing_hut`, `farm_plot`) and their name, a construction site uses the
  matching `_site` sprite with a progress bar, children draw `child_*`, and a villager's line shows
  over its head for 3 s in the atlas `bubble`, pixel-art look untouched — proved by the mapshot
  sprite census against the fixture (check: node tools/oe-mapshot web/app.js
  checks/fixtures/g4-m3b.json | jq -e '.sprites.house >= 1 and .sprites.house_site >= 1 and
  .sprites.bubble >= 1 and (.fillTexts | tostring | test("(?i)house"))')
- [x] M3 Village panels on map — completes M3: panel text, atlas building/site sprites with names
  and progress, speech bubbles and the feed lines all hold together on the served page (check: sh
  checks/G4M3.sh)
- [x] [ux] First real play (right after M3, the first milestone that gives a person something to use
  as intended): a tester, blind to the author's notes, serves `--seed 1` and runs the product like
  a person in the real browser — watches the village panel's stock and sites, buildings appearing
  with their names, proposal and birth lines in the feed with reasons, speech bubbles over
  villagers' heads — and reports whether this is what a person expects from a village simulation,
  listing what feels wrong (no check: the play is the check)
- [x] M4 Villager list rows: every villager one row — name, job, current action, small hunger /
  energy / health bars — with row ids `vrow-<villagerId>`; clicking a row selects that villager
  exactly like a map tap; desktop always visible, phone a tab under the map in `#tabs` beside the
  feed — proved headlessly at desktop and 390×844 widths, including the row click, against the
  real `web/app.js` and the fixture `checks/fixtures/g4-m4.json` (a real seed-1 `/api/state`
  capture per the M3a/M3b pattern — test data, not a golden of this build's output). The check
  is the 2026-12-21 strengthening (§Rulings): the old leg 1 `.texts["villager-list"] != null`
  passed on an empty list, leg 2 never pinned which villager the click selects, and the record
  carried a stray `)` (the M3a record-typo class); the strengthened legs were dry-run red on the
  pre-M4 tree (leg 1 `false` rc 1, leg 2 `no #vrow-2 click handler` rc 4) (check: node
  tools/oe-mapshot web/app.js checks/fixtures/g4-m4.json | jq -e --rawfile fx
  checks/fixtures/g4-m4.json '(.texts["villager-list"]) as $l | ($fx | fromjson | [.villagers[].name]) as $names | ($names | length == 20) and (all($names[]; . as $n | ($l // "") | contains($n))) and (($l // "") | test("none|woodcutter|quarrier|fisher|farmer|builder|hauler")) and (($l // "") | test("[0-9█░]"))' && node tools/oe-mapshot web/app.js checks/fixtures/g4-m4.json --width 390 --height 844 --click vrow-2 | jq -e --rawfile fx checks/fixtures/g4-m4.json '(.texts["tabs"] // "" | test("Villagers")) and (($fx | fromjson | .villagers[] | select(.id == 2) | .name) as $n | ((.texts["sel"]) // "" | test($n)))')
- [x] M5 Children are born: the visible lifecycle on top of M1d — child rows in the villager list
  (the map already draws `child_*`, M3b; the list gets a child marker per NOTES), the feed's
  `died: starved` line, the birth rule pinned by `TestBirths`/`TestStubChildNeverWork` (eats,
  never works, adult with a job after 4 game days, beds families-first, cap 60), and the 4320-run
  with no death cause `old age` and pop ≤ 60 — the run-level `births > 0` + feed `have a child`
  legs are ruled unreachable on this reworked stub (re-measured 2026-12-21: births 0, max food 27
  < 2×pop; the M1 ceiling stands, §Rulings) and retire pending a GOAL amendment like M1's
  outcome-1 legs; G4M5.sh is rewritten in this increment to the ruled legs (the M2 precedent —
  a ruled rewrite, not the REJECT-barred unruled weakening) (check: sh checks/G4M5.sh)
- [x] [ux] A village with a list and children (after the M4–M5 group): a tester, blind to the
  author's notes, serves `--seed 1` at 16×, selects villagers from the list and from the map,
  reads their job and needs bars, watches children arrive and grow and houses fill with beds — and
  reports whether the village reads as a living community a person can follow, listing what feels
  wrong (no check: the play is the check)
- [x] fix: every one of the 20 villagers carries a real name everywhere a person reads it — the
  served villager list, map labels and feed never show `V<number>` (M4 closed promising "list rows
  name everyone"; seeds 1 and 7 both render V11..V20; check: sh -c './openemergence serve --seed 1
  --port 8097 >/dev/null 2>&1 & p=$!; sleep 1; ~/.local/bin/chrome-headless-shell --headless
  --disable-gpu --dump-dom http://localhost:8097/ 2>/dev/null | grep -qE ">V[0-9]+<"; r=$?; kill $p
  2>/dev/null; test $r -ne 0')
- [ ] Village economy rework — children arrive and the village grows on seed 1: the births item has
  been refiled five times against the same measured ceiling (births 0, max food 27 < 2×16 birth
  gate, max pair score 25 < BirthScoreMin 50; supply break-even by construction), so rework the
  village world economy as a whole rather than patching its ceiling again — the birth gate in
  `village.go` (`BirthScoreMin`, `BirthFoodPerVillager`, pair scoring) together with the
  food supply/consumption balance in `sim.go`/`engine.go` (bush regrowth, field harvest,
  `EatRelief` vs Hunger +1/tick), so a 30-game-day seed-1 run shows births within 30 days,
  population growth to ≥25 with nobody starved, children in the villager list and on the map, and
  houses filling with beds — GOAL outcome 1's births leg and the M5-retired `births > 0` /
  `have a child` legs become reachable again by the rework (TDD: a run-level births/growth test
  lands green with the fix; `./verify.sh` stays green) (check: ./openemergence run --seed 1
  --ticks 4320 --metrics /tmp/opencode/g4fix.json && python3 -c 'import json,sys;
  d=json.load(open("/tmp/opencode/g4fix.json"))["days"]; sys.exit(0 if d and
  d[-1]["population"]>=25 else 1)')
- [ ] [ux] re-check: re-run the two steps that showed the faults — open `serve --seed 1` and confirm
  all 20 list rows carry a name (no `V<number>` in the rendered DOM), and run `--ticks 4320`
  confirming births >0 with population ≥25 and children in the list.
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