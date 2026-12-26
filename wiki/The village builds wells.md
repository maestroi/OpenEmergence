# The village builds wells

Goal-9 M11. A village with somebody who knows builds wells: water for fires and
a quicker field beside one. See [[Somebody thinks of it]] (the idea),
[[Fire fought with water]] (the helpers) and [[Fire burns down]] (what burns —
the well never does).

- **verified (our build)**: `buildingSpecs` carries `well` {4 wood, 10 stone, 24
  work, 2x2} and `parsePropose` accepts it; `wantsWell()` in `internal/sim/well.go`
  is `evolveOn()` + a living knower + wells standing or begun fewer than
  `max(1, people/well_people)`; `lacks()` returns "well" right before
  `return w.wished()`; `allowed("well")` needs a living knower and
  `proposeReason` answers `nobody knows how to build a well`; a begun well is
  finished by anybody (the build path never consults `allowed`).
- **verified (our build)**: `rate("well")` calls `rateWell` — least sum over
  buildings that burn of the smaller of distance to water or a well now and
  distance to the spot, `why` `Close to buildings that are far from the shore.`
  `fightStep` draws on any walkable square beside a finished well
  (`nextToWell`); a planted square within `WellRange` 5 (Manhattan, to the
  footprint) of a finished well gets one extra growth on the ticks where
  `tick*well_growth/100` steps up, not in winter; a well never burns, is never
  moved or upgraded and `demolishReason` refuses it; `Gives` says
  `Water to put out fires; fields within 5 steps grow N% faster outside winter.`
  `DayStat.Wells` counts the finished wells.
- **verified (our build)**: rules `well_people` 20 (1-200) and `well_growth` 25
  (0-100) at the registry end — 74 numbers now (README/TRY-IT re-counted).
  `TestWellBuilt`: one knower one well, 40 people two, none without a knower
  (also hand-proposed), every level of `disasters`; the well fire out in 22
  ticks against 86 for the shore fire (≤ two thirds); the near field ripens in
  231 against 288 ticks (≤ 0.82); winter equal; half-built save goes on the
  same hash.
- **theory**: the art (`well`, `well_site` in `tools/gen_fire_art.py`, frames in
  `web/art/atlas.json`, `BUILDING_NAMES.well`) is drawn in the fire sheet's
  palette and eyeballed, not page-tested — the page leg is a later item.
- **ruled out**: adding the well to `stages`' `builds` — GOAL says "A well needs
  no stage, only somebody who knows"; `allowed` handles the well on its own.
- Traps: `yearsTick` resets `calendar.Start` to the current day while
  `calendar.Year == 0`, so a prepared winter world must set
  `calendar{Year: 1, Start: -30}`; the brain is not part of a save — a save test
  that ticks after `LoadSave` must re-set `always("builder")` (as [[Fire keeps
  out]] found).