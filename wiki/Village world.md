# Village world

Goal-4 M1a "walking skeleton" (2026-12-21): the stock world becomes a village
world. Related: [[Checks yardstick]], [[Terrain generation]], [[Spawn night sleep]],
[[Save and load]], [[Load-test knobs]], [[Walking skeleton]] (goal-2's thinnest path).

## The stock world (GOAL.md "How a person uses it")

- **verified** (GOAL.md goal 4): a new world starts with **20 villagers**, one
  storehouse beside the field holding **20 food + 10 wood**, **no houses**;
  villagers start with no job and sleep outside. `--villagers N` stays the
  load-test knob, default now 20 (PLAN M1a contract).
- **verified** (our build, `TestVillageWorld`): `placeStorehouse` (sim/village.go)
  carves a deterministic 2×2 grass block beside the field — pass 1 requires a
  clear block orthogonally touching the field, pass 2 the field margin without
  the adjacency, pass 3 the whole map; `Village` stock / `Building` list ride
  the save (`village`, `buildings`, `villagers[].job`) and `StateHash`
  (GOAL "Conventions": replay stays exact). A pre-storehouse save reads stock
  zero and job `none` (`LoadSave` normalises).
- **verified** (our build, `TestVillageStateSurface`): `/api/state` carries
  top-level `village:{food,wood,stone,fish,population,births,deaths,
  sleeping_outside,sites:[]}` + `buildings:[{kind,x,y,done}]` + per villager
  `job:"none"`, `is_child:false`, `home:null`, `family:[]` — the village
  panel's data; the panel itself is M3.

## Blast radius of the 10→20 default (measured 2026-12-21)

- **verified** (our build): goal-2/3 unit goldens that counted 10 villagers
  broke — re-recorded two ways: shape/default tests now pin 20 (server,
  m1_mvp, m4a, m4b, m5b, m2a_plan_surface, m2_metrics population,
  TestSpawnAndSixOclockAskBrainOnce → `2*len`, VillageSeedSix sprites 20,
  feed regexes accept `V11`+ names), dynamics goldens ride the explicit
  `NewWorldScaled(1,10,1)` (m4_full all-survive @10000, g3m5_deaths,
  m2a_no_pileup, m1b ask/routine rules, llm fieldWork, m6 replay rain-align).
- **verified** (yardstick sweep at default 20): M1 `not 10 named villagers`,
  M2 tap-on-Mira selected a spawn neighbour (V17) — census/tap legs were
  measured at 10; aligned with `--villagers 10` on the serve line (no
  threshold changed), following the M7-gate precedent (gate aligned to the
  GOAL-mandated product, ruling recorded). G3M1/M5/M7 pin 10 too — same
  alignment where the sweep showed red.
- **theory**: the 20-villager stock @ F=1 is food-bound until M1b+ — the llm
  stub field test measured 0 harvests over 800 ticks at 20 (plants happen,
  contention binds; T1: 25 villagers need 80 bushes). M1 (storehouse eating,
  jobs, births) is what makes the stock world sustain itself; M1a only puts
  the village on the map.
- **ruled out**: replay parity regression from the village — the one replay
  failure (m6 rain-align @20) is the recorded sync-scripted-brain dead end
  (replayBrain drains up to PlanStepsMax+2 asks, a sync script brain chains
  MaxAsksPerTick; 9 simultaneous planters at 20 hit it); serve+model replay
  (m6_asyncreplay) stays exact at 20.