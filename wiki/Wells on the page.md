# Wells on the page

Goal-9 M13 (wells on the page, `checks/G9page.sh well`). Status: **not built —
the item's premise is false on seed 1**; see below. Related: [[The village
builds wells]], [[Somebody thinks of it]], [[Fire on the page]], [[Fire in the
report]].

- **verified (our build)**: the item's save recipe never yields a save with a
  finished well *and* a knower on seed 1. With the item's rules file
  (`disasters` 3, `fire_chance` 300, `idea_chance` 200, `ruin_days` 40),
  `run --seed 1 --llm stub --save` gives: day 100 — 13 knowers, **0 wells**
  (buildings: 2 houses, 1 storehouse, 8 farm plots, 1 ruin; 17 fires already);
  day 200 — **0 survivors, 0 wells, 0 knowers**; day 300 — **0 survivors, 0
  wells, 0 knowers**. Extinction is absorbing and a finished well is never
  removed (`demolishReason` refuses a well, a well never burns), so no other
  day count can hold both either. Commands and outputs recorded in NOTES.md
  2026-12-26.
- **theory**: `fire_chance` 300 at level 3 is ~7.5x the default 40 the GOAL
  outcome-1 bands are calibrated on (chance `fire_chance * levelPct / 100000`
  per day = 0.9 at 300x300, measured 17 fires in 100 days); the village is
  worn down by hunger, not burned outright, and never banks the 10 stone for a
  well. M15/M16 own the balance at the default rates; GOAL outcome 4 asks for
  wells at `disasters` 2 with the default `fire_chance`, which M11's QA already
  showed works (60 wells on seed 1 at `fire_chance` 60, `well_people` 1).
- **verified (our build)**: the page pieces M13 needs mostly exist already:
  `buildingJSON` carries `gives`/`why`, `tapBuilding` prints
  `Name. gives why` (so a well tap already reads `Well. …`), `BUILDING_NAMES`
  has `well`, the atlas has `well`/`well_site` frames; only the `renderSel`
  line `Knows · how to build a well` (gated on `v.knows`) is missing.