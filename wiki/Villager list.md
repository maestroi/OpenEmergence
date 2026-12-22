# Villager list

Goal-4 M4: the `#villager-list` rail — one row per villager
(GOAL "How a person uses it").

- **verified (GOAL.md "How a person uses it")**: every villager one row —
  name, job, what it is doing now, and small hunger/energy/health bars; row
  ids `vrow-<villagerId>`; tapping or clicking a row selects that villager
  just like tapping it on the map; desktop always visible, phone a tab under
  the map in `#tabs` beside the feed.
- **verified (our build)**: `renderVillagerList(s)` in `web/app.js` (called
  from `poll()` beside `renderVillage`) fills `#villager-list` — portrait
  icon (atlas-manifest math, like renderSel's), name, job word, `describe()`
  current action and three `needBar` bars; each row carries `id="vrow-<id>"`
  and a click through the same `select()` path as a map tap. The tab row's
  labels are re-applied by app.js to the static buttons — the headless proxy
  sees no static HTML, so `texts["tabs"]` can only come from the page script
  (real browser: same-text no-op + re-append; index.html keeps the static
  buttons `TestM2APhoneLayoutStructure` greps). Proven:
  `node tools/oe-mapshot web/app.js checks/fixtures/g4-m4.json` — all 20
  fixture names + a job word + bar glyphs in the list text, and
  `--width 390 --height 844 --click vrow-2` selects villager id 2 (Ana) in
  `#sel` with `#tabs` carrying Villagers (both legs rc 0, 2026-12-21);
  `TestG4M4VillagerListHeadless` seen red pre-implementation (names/jobs/
  bars empty, `no #vrow-2 click handler`); `sh checks/G4M4.sh` rc 0.
- **verified (our build)**: `tools/oe-mapshot` elements created via
  `createElement` now carry a working `id` (registering in `els`) and click
  handlers keyed at call time, so `--click vrow-<id>` drives page-created
  rows like any element.
- **the fixture**: `checks/fixtures/g4-m4.json` is a real seed-1 `/api/state`
  capture (tick 0, 20 villagers) with the job column set (fisher/farmer/none)
  — test data per PLAN's fixtures ruling, not a golden of this build's output.
  Re-captured 2026-12-21 (name fix): villagers 10–19 now carry the stock
  world's real names (Luna..Nils) instead of the old `V11..V20` placeholders;
  the rest of the tick-0 state is unchanged (the rename kept the economy
  bit-identical — [[Village world]]).
- **verified (our build)**: goal-4 M5 — a child in the state (`is_child`)
  gets a child row: `renderVillagerList` marks it with a `child` span
  (`.child-tag`) beside the name and the dedup key carries `is_child`; the
  map already draws the atlas `child_*` sprites (M3b, `villagerSprite`).
  Proven: `node tools/oe-mapshot web/app.js checks/fixtures/g4-m5.json` —
  the fixture child (Bea, id 4) in the list with exactly one `child` marker;
  `TestG4M5ChildListHeadless` seen red pre-change (0 markers) and green
  after; negative controls — child-less fixture rc 1, old HEAD app.js rc 1;
  `sh checks/G4M5.sh` rc 0 (MILESTONE-MET).
- **the fixture**: `checks/fixtures/g4-m5.json` is `g4-m4.json` (real seed-1
  capture) with villager 4 flagged `is_child` — test data per PLAN's fixtures
  ruling, not a golden of this build's output.
- **ruled out (scope)**: an atlas child *sprite* portrait in the list — the
  DOM row has no synchronous access to the atlas frames (`art.people` is the
  villagers.png grid manifest; the atlas loads async through art.js), so the
  list's lifecycle surface is the text marker; the sprite lives on the map.
  The job column stays text too — an atlas job icon alone can never satisfy
  the M4 check's `none|woodcutter|…` textContent leg (the first icon-only
  draft failed the test for exactly this).- **G4M5.sh run-level births legs restored (M5b, 2026-12-22)**: the script now
  also demands a day row with `births > 0` and a feed `have a child` line on
  the seed-1 4320 run, beside the landed legs. **verified** (our build): red by
  design until M1 — `sh checks/G4M5.sh` rc 1, `FAIL: no day row carries births
  > 0 …; max births/day 0` after three landed legs PASS; legs falsified on
  synthetic metrics/feed (zero-births rows → rc 1, births>0 → rc 0; birthless
  feed → rc 1, birth line → rc 0).
 The 2026-12-22 QA reopen ("G4M5.sh still retires the run-level legs ... never
 asserts births > 0") is **ruled out**: it predates b076d5f, the tree's latest
 commit on the script, which added leg 4 (`jq -e 'any(.days[]; .births > 0)'` +
 `grep "have a child"`, lines 69-72) and updated CHECKS.md's M5 bullet; the
 loop's own run and a re-run both show that restored leg present and failing
 (`max births/day 0`), not a missing leg. M5b's check stays red by design until
 M1 (the lead's focus item); DIRECTION parks M5b behind M1.
