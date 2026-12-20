# Load-test knobs

T1 (TICKETS): `--villagers N` (default 10) and `--resource-scale F` (default 1)
on `run` and `serve`, so a load test measures the model, not a shortage.
Implemented as `sim.NewWorldScaled(seed, villagers, F)`; `NewWorld` is
`NewWorldScaled(seed, 10, 1)` — **verified** (our build):
`NewWorldScaled(1,10,1).StateHash() == NewWorld(1).StateHash()`, and the full
goal-2/3 suite passes unchanged.

## The scaling formulas (our design, measured)

- Bush count: `20·F²` — **verified** (our build, seed 1, 25 villagers, 1440
  ticks): 40 bushes (20·F) end with `survivors: 24`; 80 (20·F²) with 25.
  Foraging *contention*, not total supply, binds under load: with 25 villagers
  most nearby bushes are shared/claimed (`bushShared`, path-endpoint claims),
  so targets go far and hunger hits 100.
- Bush capacity: `5·F` berries; regrowth: every `36/F` ticks; field side:
  `ceil(sqrt(16·F))` tiles at (30,30). All identity at F=1.
- Knobs ride the save doc (`villagerCount`, `resourceScale`, omitempty) so
  replay and `--load` keep parity; `LoadSave` re-derives cap/regrow/field side
  from them (**verified**: TestLoadKnobs round trip hashes equal).

## Death sentence the knobs must outpace

A hunger-100 villager never re-decides while walking (the need-ask loop skips
`len(path) > 0` — deliberate, recorded in [[Ask budget]]) and sleeps through
hunger (Bea, seed 1 scale 2: slept t=276–325 beside a 7-berry bush, woke, plan-
walked past stocked bushes, died t=341). GOAL pins the routine sleep and the
6-tick spacing; wiki [[Ask budget]] pins the walker skip. **Ruled out** as
fixes (measured): need-ask for walkers — 25/25 in the load world but harvest
121→0 in the default world over 800 ticks, breaking GOAL outcome 3's
rain>dry; mid-walk plan-step invalidation ("the bush is empty" → decision) —
24/25 and TestM4FullMilestone fails; cap/regrow-only F² scalings — 24.

## Supply ledger and the M6-speed load test

`sim.NewSupplyLedger(villagers, F)` books one game day of every resource
source against demand, from a real `NewWorldScaled`: bush supply
`bushes·144/regrow` (= 80·F³ berries), field supply `tiles·2·144/288`
(= ceil(sqrt(16·F)) food), demand `villagers·144/30` food — **verified**
(our build, TestLoadTestSpeeds): stock F=1 96 vs 48 for 10 (fed), 96 vs 120
for 25 (short — measured 17/25 survivors); F=2 676 vs 120 (fed, 25/25).
README "Supply and load" states these numbers. Fixed vs auto day length on
the supplied map give identical per-tick state hashes (`SaveDoc.Hashes`
prefix over 2 game days at fixed 4× vs auto/--day-min) — **verified** (our
build). Dead end found here: comparing final `StateHash` after a wall-clock
paced run is flaky — `stepWorldPaced`'s stop can overshoot the target tick by
one under CPU load, so the worlds end at different tick counts; compare the
per-tick hash prefix over the common tick count instead (5/5 stable under a
concurrent full-suite load).

Related: [[Ask budget]], [[Stub day plans]], [[Checks yardstick]]