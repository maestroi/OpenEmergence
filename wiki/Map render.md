# Map render

M3b: the page draws the world — the 64×64 map and the named villagers — from `/api/state`.

- **verified (GOAL.md L6/L25, reference data)**: the page shows grass, trees,
  water, berry bushes (20, up to 5 berries) and a farm field; villagers are
  coloured circles with their names above, moving smoothly between tiles.
- **verified (our build)**: `/api/state` gained `bushes[{x,y,berries}]`
  (`cmd/openemergence/server.go`; sim's `Bushes()` already existed).
  `TestM3BStateCarriesBushes` red (`bushes: want 20, got 0`) → green;
  `TestM3BAppJSUsesGraphicsTextHelpers` red (`Graphics` missing) → green.
- **ruled out (QA headless drive, 2026-12-19)**: the first M3b pass claimed the
  map was drawn, but `drawMap` was defined and never called — the recording
  DOM shim's op log had zero tile rects (villagers only) and rasterized
  frames were pure background. Greps and state JSON could not see this
  (LESSONS.md: greps can't see rendering).
- **verified (our build)**: fixed by calling `drawMap(s)` in `poll()`;
  `TestM3BAppJSDrawsMapHeadless` (`tools/oe-mapshot`) asserts exact draw ops
  against a known state: 4096 tile rects (1366/1365/1365), 20 bush circles,
  16 berry circles, 10 names. Villager positions lerp between polls (rAF,
  450ms); the page polls every 500ms.
- **superseded → verified (our build, M1a rung-1 second half, 2026-12-19)**:
  the renderer is now the vendored PixiJS — `app.js` builds a
  `PIXI.Application`, draws the static tile layer and the live villagers/rain
  as `PIXI.Graphics`, names as `PIXI.Text`; the offscreen-canvas cache and
  its blit are gone (the compositing claim became "≥2 layer children on the
  PixiJS stage"). `oe-mapshot` grew a PIXI recording shim (`pixi:
  {graphics,texts,stageChildren}`); the hand-made `<canvas>` left
  `index.html`. Headless proof: item check rc 0 and its 1280×800 screenshot
  carries 226,094 grass pixels (census 1,143 colors). Dead end: Pixi v8
  `init()` resolves with a boolean, not the app — `.then(a => app = a)`
  made `app.stage` undefined (console: `Cannot read properties of undefined
  (reading 'stage')`); reference `app` via closure instead.
- **ruled out → superseded (M5a, 2026-12-19)**: at M3b time the sim had **no
  farm field** (no field/plant/harvest code) and the page's `s.field` branch
  drew nothing. M5a built the field in the sim (16 tiles, `FieldTile`,
  plant/harvest) and `/api/state` now emits `field`, so the branch fires —
  see [[Rain and field]]. M2c's old checkmark still claimed a ripening field
  the code never had at the time.
- **note**: a stale `oe-m3b serve --port 8904` from the rejected 10:44
  attempt (pid 3876050, exe deleted) squatted the item check's port and
  served the old app.js — the first verbatim run failed at `grep Graphics`;
  killed by exact PID, then the check passed (exit 0).
## Goal-4 M3b: atlas buildings, sites, children and speech (2026-12-21)

- **verified (our build)**: `buildings(s)` in `web/app.js` (called from
  `drawMap`, own change key) draws done buildings from `s.buildings` with
  `art.sprite(kind)` (atlas `house`/`storehouse`/`fishing_hut`/`farm_plot`,
  bottom-centre anchored on the footprint) plus a `PIXI.Text` name above,
  and open sites from `village.sites` with the `<kind>_site` sprite + a
  two-rect progress bar; children (`v.is_child`) draw `child_<dir>_idle`
  atlas sprites (direction swap in the frame loop); a talking villager
  (`speaking()`: action `talk`, last tick == state tick) draws the atlas
  `bubble` + its `last[-1].say` line over the head, kept 3 s by a
  `speakUntil` timestamp. Boot now awaits `art.ready` (the atlas loader).
  Proven headlessly: `node tools/oe-mapshot web/app.js
  checks/fixtures/g4-m3b.json` — census house 1 / house_site 1 / bubble 1 /
  storehouse 1 / child 1, name texts `house`+`storehouse`;
  `TestG4M3bMapSpritesHeadless` pins it (red pre-implementation: 0 of each).
- **verified (our build)**: `tools/oe-mapshot` now runs `web/art.js` after
  `art/manifest.js` (the real page's index.html order), serves
  `/art/atlas.json`, and reports `fillTexts` as the drawn strings (v8 passes
  `{text,style}` — the shim reads `.text`); the old goal-3 map test's parse
  followed (`len >= 10`). Fixture `checks/fixtures/g4-m3b.json` = the real
  seed-1 capture + a done house, a talking Mira and one child (test data).
- **note**: no `/api/state` or ARCHITECTURE.md change — buildings, sites,
  `is_child` and `last[].say` all ride the M1a/M1c/M1d state contract.
- **verified (our build + yardstick)**: M3 closes — `sh checks/G4M3.sh` rc 0
  (2026-12-21, tree e348fce): the served-page census holds bubble 1 through a
  talk entry in villager 0's `last[]`. The script's old top-level
  `villagers[].say` injection was an invented premise (PLAN §Rulings
  2026-12-21); repaired in place keeping every assertion, negative control
  (old shape re-injected) fails rc 1 `missing building/site/bubble sprites`.
  G4M4.sh's header still names the same invented `say` field — repair when
  the M4 item is reached.

## Name overlap layout (M8a)

- **verified (GOAL.md "Conventions", our build)**: `layoutNames` in `web/app.js`
  resolves the name boxes every frame — a name that would overlap an
  already-placed one moves up until clear (villagers-array order = later) —
  and records them on `window.__nameBoxes` (`{x,y,w,h}` CSS px, viewport
  coords). `TestM8aNameBoxes` (real Chromium 390×844, `serve --seed 1`)
  asserts ≥10 boxes, pairwise non-overlapping, a box touching the viewport
  fully inside and ≥1 name on screen: PASS after;
  red before (`__nameBoxes` never set); negative control (up-shift disabled in
  a /tmp worktree) → overlap leg fails on the seed-1 field scene, rc 1.
- **verified (our build, 2026-12-21)**: PR #5's camera pan (`app.stage.x/y`,
  phone zoom 1) was missing from the recording — boxes landed at raw world
  coordinates (x ≥ 456 at 390 wide). `layoutNames` now maps through
  `app.stage.x/y + left*mapScale`; `TestNameBoxesTrackCamera` pins it (box
  nearest the viewport centre within 80px — red pre-fix at d=291). Off-view
  villagers still map outside the viewport, hence the re-recorded M8a clause.
- **verified (2026-12-25)**: edges.png row 0 is the path frames (sand
  (244,207,135)), row 1 the water frames (`water: 16`: blue (51,158,187),
  teals (99,216,209)/(180,241,215)). The M1/M3 censuses counted row 0's sand
  as the "water bank"; the rule `layout` (`hasDoors` → `roads.clear()`)
  removes that sand by design once buildings have doors, so the census read
  water 0 while `tools/oe-mapshot` on the live state issued 375 `bank` draws.
  The lake is real and drawn (seed 1: 195 water tiles at rows 1-12 and 42-56)
  but outside the centered zoom-2 view of an 800px window (visible y 24-40).
  Re-recorded: row-1 night blends in a 1400px-tall census window (water
  13469 px vs the unchanged >1000 threshold); uniform-image control fails at
  water 0. `sh checks/M1.sh` and `sh checks/M3.sh` → PASS after.
