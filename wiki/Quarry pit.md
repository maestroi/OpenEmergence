# Quarry pit

Goal-7 M1b, the stone inflow the village's next stages ride on.

## What GOAL.md says
- 2x2 with a door, like a storehouse; buildable from the wooden camp on; costs only wood (a village with zero stone can build one). **verified** (GOAL.md "Quarry pit" + "Facts about the target").
- Quarriers work at it from its door; it never runs out but gives stone more slowly than a loose rock. **verified** (GOAL.md).
- A model-less village builds one when the rocks it can reach are nearly used up, and uses loose rocks first. **verified** (GOAL.md).
- A rock holds 10 stone and is then gone; most villages on a map of 64 use every rock between day 60 and day 80; seeds 512/612/621/650 never had the 40 stone for a stone village. **verified** (GOAL "Known from measurements").

## What the build does now (our build, pinned by TestG7M1bQuarryPit, internal/sim/g7m1b_quarry_test.go)
- Kind `quarry_pit` in `buildingSpecs`: `{wood 12, stone 0, work 16, 2x2}`; joins the wooden camp's `builds` (allowed camp-on); `name()` renders "quarry pit". Numbers are free per GOAL "What may change". **verified** (our build: the test's spec leg, green).
- Engine `quarry` action: a loose rock beside the villager wins first (6 ticks/stone, `quarry_work`); otherwise a done pit's door tile yields 1 stone per `QuarryPitWork` 10 ticks, banked per building in `w.pitWork` (rides the save `pitWork` and — guarded on non-empty — the state hash, so pit-less worlds keep their pre-goal hash). The pit never spends rock tiles. **verified** (our build: dig legs, green; red shape pre-implementation: "buildingSpecs carries no quarry pit").
- `lacks()` (the model-less builder's wish list) names `quarry_pit` as its second case — after critical food — when `evolve` is on, `len(rockAt) > 0` and total rock stone < `QuarryRocksLow` 20, and no pit stands or is opening. `cut()` walks the quarryman to rock tiles or pit doors; the engine's rock-first order keeps loose rocks first. **verified** (our build: wish + site legs, green).

## Dead ends / rulings measured here
- The `len(w.rockAt) > 0` gate is load-bearing: without it the wish fires in the goal-4 hamlet/meadow test worlds (rocks stripped by design) and 5 evolve tests broke (measured: TestEvolveUpgrade "nothing better than a quarry pit yet", UpgradesByItself, Demolish, DemolishFarmPlot, MakesRoom). A rock-less world has no rock economy to use up; the wish waits until one rock still stands. **verified** (our build: the 5 reds, then green with the gate).
- Rock-first assertion must compare total rock stone, not one tile: `findRock` returns a map-order pick whose stand tile can touch a different rock (suite-run flake seen once, then fixed). **verified** (our build: the failing suite run, then green x3).
- The wish sits below critical food and above storehouse/house: M1's seeds 512/612/621/650 need the stone inflow by day 120; whether that holds is M1's yardstick's job (G7M1.sh), not pinned here. **theory** (unmeasured at seed scale).

Related: [[Goal-7 outcome gates in CI]] (the outcome-1 ratchet closes at M1).
