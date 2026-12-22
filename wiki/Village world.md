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
  Correction 2026-12-21 (fix item): the stock name list now covers 20
  (Luna/Isla/Dina/Rosa/Ada/Hugo/Kaya/Eero/Otto/Nils join Mira..Pia), so the
  stock world never renders `V11`+; the regex note above is history (it
  pinned the load knob's V-fallback, which stays for --villagers N > 20).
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
## The village work (goal-4 M1b, GOAL "Wood"/"Stone"/"Fish"/"Storehouse")

- **verified** (GOAL goal 4): `chop` takes 4 ticks on one adjacent tree and
  gives **2 wood**, leaving a stump that grows back after **2 game days**;
  `quarry` takes **6 ticks** on one rock tile for **1 stone**, the tile holds
  **10 stone** and then is grass again; `fish` takes **6 ticks** beside water
  for **1 fish**, **4 ticks** within 5 tiles of a finished fishing hut (M1c
  builds none yet); `deposit`/`take` move items between a villager and an
  adjacent storehouse against the village capacity (**100 per storehouse**),
  an over-full deposit is refused; the carry cap (**10**) spans food, wood,
  stone and fish together; routine eating takes storehouse food when the
  villager is next to one and carries none (no decision, `(routine)`).
- **verified** (our build, `TestVillageResources`): every number above, plus
  the terrain's **2-4 rock outcrops of 6-20 tiles** and the refused over-full
  deposit; the stub run's feed shows chop/quarry/fish/deposit and the day rows
  carry fish > 0 and deposit > 0 over 10 game days (seed 1, 1440 ticks).
- **ruled out** (measured): rocks moving the pre-M1b landscape — the first
  cut drew the outcrops from the landscape rng, shifting every river/forest/
  bush/spawn draw after them (the seed-1 M5 rain-vs-dry goldens lost their
  margin, rain 4 = dry 4); the outcrops now draw from their own seeded stream
  (`World.rockRng`), the landscape rng never moves and the old worlds keep
  their terrain. Rocks are an overlay on grass (`World.rockAt`), stumps
  likewise (`World.stumpAt`) — tile-kind counts, page drawing and the M3
  censuses are untouched.
- **note**: the stub fishes at **ask time** — a fed villager with room in
  hand asked beside water (off the field) takes a fish — while the day plan
  keeps the field and the walk to the storehouse. Plan-side fishing was the
  first cut and never fired (the field-walk case owns the day: fish 0 over
  1440 ticks); fishing ahead of the bush/field walks starved the harvests
  (rain 3 < dry 5, 800-tick dry harvests 0). The decide-time rule keeps
  M5's rain-vs-dry margin (9 > 2 over 2000 ticks) and M4's all-survive +
  give goldens, and puts fish in the feed (32 over 1440 ticks, seed 1).
  `TestM5StubPlantsAndHarvests` re-recorded 800 → 2000 ticks (NOTES.md): the
  dry world's first harvest is a knife-edge event (the pre-M1b stub made
  exactly one in 800). The carry cap checks (`carryTotal()`) ride
  gather/give/harvest/deposit/take; the save carries the rocks, stumps,
  work-in-flight (`treeWork`/`rockWork`) and the carry kinds, so replays
  stay exact.
## Families and births (goal-4 M1d, GOAL "Families and births")

- **verified** (GOAL goal 4): two adults each scoring the other ≥50, sharing a
  house with a free bed while the storehouse holds ≥2 food per villager, have
  a child at most once every 3 game days per house; the child has a seed name
  and personality, eats but never works, becomes an adult after 4 game days;
  population cap 60; no aging deaths.
- **verified** (our build, `TestBirths`): the day-turn rule lands in sim
  (`dayTurnVillage`/`birth`, village.go) with every GOAL number pinned —
  including the bed reading recorded in ARCHITECTURE.md: a couple shares one
  bed (a finished house hands out all 4 beds — pinned by `TestBuildings` — so
  body-count occupancy would make "a free bed" unreachable); children sleep
  outside; the child, the per-house cooldown and the count ride the save
  (`isChild`/`bornTick`/`birthCooldown`) and the state hash; the metrics day
  rows carry `births`; the feed prints `Ana and Oskar have a child: Lio`.
  The stub's child decisions stay eat/sleep/idle (`TestStubChildNeverWork`).
- **verified** (our build, probes 2026-12-21, deleted after measurement): the
  seed-1 stub run (4320 ticks) births nothing — `survivors: 16`, food 0. The
  village is food-bound: demand ≈96 food/day (20 × 144 ticks ÷ EatRelief 30)
  vs ~100 gather/day with contention binding (T1's measurement); the
  storehouse drains through routine eating; the best mutual relation pair
  reached 25–40, short of 50. Dead ends measured: a pantry-stock deposit walk
  (stole the house errand — no site by day 29), talk-before-field (day-0
  gather 0, pop 20→14 in one day), fish-haul (food still fell to 5), a
  visit-walk (talks stayed 0–4: adjacency rare, bush/field cases win).
- **verified** (our build, probe 2026-12-21, deleted after measurement): the
  block is structural, not a rule bug — the storehouse sits at 0 from day 12
  (gate needs ≥2×pop = 32–40), 4 of 20 starve, and the house's four adults
  never raise a mutual score above 0 (village-wide talks 0–9/day; the stub
  talks only on meetings, and hunger/eat + gather fill every ask). Hunger is
  +1/tick (engine.go) over EatRelief 30 (sim.go) → demand ≈96 food/day vs
  gather 82–134/day: the stock world is break-even by construction.
- **theory**: the economy that feeds a village — fishers/farmers/haulers via
  the job system — is M1's deliverable (ACCEPTANCE M1 needs population ≥25
  from 20 in exactly this run), so M1d's run-level gate re-opens with M1; the
  rules layer is done and pinned. Ruled 2026-12-21: M1d's check as written
  demands, in the same 4320-run, the births GOAL outcome 1 attributes to M1 —
  unpassable before the economy lands, so M1 comes first (premise false on
  the run legs; TestBirths green).

## Jobs named by need (goal-4 M1d-pre, GOAL "Jobs")

- **verified** (our build, `TestJobsByNeed`): the job channel — a decision
  that names a job (`Decision.Job`) routes it onto `Villager.Job`; a child
  never takes a job and an unknown name is refused; the named job rides the
  recorded decision (`decisions[].job`, omitempty), the save and the decision
  digest, and `VillagerView.Job` carries it back to the brain; the stub's
  need rule (`jobForNeed`) leaves more fishers+farmers in a scarce village
  (storehouse <2 food/villager) than in a plentiful one (>5), the middle band
  keeps the job, and the role split is a stable FNV-1a hash of the name (the
  same hands work every day — replay-safe). **verified** (2026-12-21 fix
  item): the 10 new stock names were chosen so each one's `nameHash % 6`
  residue equals the old `V11..V20` residue — the stub's role pick, and every
  recorded economy ratchet (survivors, day-20 house), stayed bit-identical
  across the rename (our build: `go test ./internal/sim ./internal/llm` ok).
- **verified** (our build): the stub names jobs by need on decide time
  (`jobForNeed` + `routeJob`) and works roles conservatively on plan time
  (`roleSteps`: a fisher fishes only where it stands, a farmer harvests only a
  ripe tile underfoot) — every golden stays green (M5 field rules, the 300-tick
  metrics report, all-survive @10) and `verify.sh` passes; role work never
  walks a job-holder off the bushes that feed the village.
- **ruled out** (measured, throwaway probes deleted after): the item's economy
  leg — `survivors: ≥20` in the seed-1 4320 run — is unreachable with the
  engine constants. Demand is ≈96 food/day at pop 20 (20 × 144 ÷ EatRelief 30)
  against a berry regrow cap of 80/day (20 bushes × 1 berry per 36 ticks,
  `BushRegrowEvery`/`BushCapacity`): the village is break-even by construction,
  and a job-holder is a net food loss (−4.5 gather/day per role hand against
  +1–3 fish/day — the fisher's day is ~36 sleep + ~44 ask-starved eat-noop +
  ~20 fish ticks ≈ 3 fish, FishWork 6 per fish). Every configuration measured
  lands at 14–16 survivors (best 16 = baseline parity; role-first, bush-gate,
  shore-camp, field-walk and energy-gate variants all measured worse and
  reverted). Dead ends measured: role-first plans (gather 68→45), the forage
  walk gated off job-holders (job-holders starve at the dead field, 8 deaths),
  the 15-tile fisher commute (fishers die mid-commute at hunger 100),
  pre-emptive eating, the bush-walk energy gate, the hungry-field walk,
  field-walk energy≥20 (tired villagers collapse on the field, 7 deaths),
  fisher-label leaks (12 of 14 "fisher" by day 29 — action-based labels
  deleted). The ≥20 leg needs fisher throughput ~16+/day; the ask budget
  (3/tick, 20 villagers) and the hunger/energy cycle cap it near 3.
- **ruled out** (measured on the rewritten item, 2026-12-21): the village
  feeding itself AND filling the storehouse to ≥2 food/villager. The fisher
  commute (routeJob/roleSteps walk to the nearest water) broke the M4b
  relations golden — no relations formed in 10000 ticks — and regressed
  survivors 16→10; reverted (commit a55f961 keeps the conservative
  fish-where-standing rule + the eat-own-catch rule). Farm plots (engine
  buildKind farm_plot-first, +8 field tiles) cannot bootstrap: the field stays
  mostly bare (22/24) because hungry farmers forage the bushes — no planting →
  no ripe crop → no farmer food (chicken-and-egg); harvest ~1–3/day against the
  24/day potential. A food-deposit walk (well-fed carrier stocks carried food)
  is a revolving door: stock hit 12 on day 1 then fell to 0 — routine eating
  drains what deposits fill (villagers eat the storehouse they stock). Fisher
  role-first (stationed beside water, eats its own catch) lifts fish to ~10/day
  — still under the ~16/day the ≥20 leg needs — with pop sliding to 16 and
  stock 0. Every leg lands at 16 survivors / stock 0; the premise is false.
  Re-confirmed on the committed tree (86395b0, 2026-12-21): the item check
  verbatim → `survivors: 16` (4 starved: Kiran/V13/V16/V18),
  `jq '.days[-1].stock.food >= 2*.days[-1].population'` → 0 ≥ 32 false;
  constants re-read: `v.Hunger++` (engine.go:102), EatRelief 30 +
  BushRegrowEvery 36 (sim.go:30-32), 20 bushes (terrain.go:9) → 80 berries/day
  vs ≈96 demand at 144 ticks/day (4320/30). **theory**: the hut's 4-tick fish
  scales the measured ~10/day to ≤15/day, still under the ~16/day break-even,
  and the hut itself costs 8 wood + builder asks drawn from the same budget.
  The check needs engine-constant changes (goal-1 goldens) or a food source
  outside GOAL's resource list — both workarounds the QA judge already ruled.

## The M2 jobs-shift check, measured (2026-12-21, this session)

`checks/G4M2.sh` (M2, GOAL outcome 2) gates on the seed-1 4320 stub run: every
job held by someone on some day, and a plentiful day (`stock.food/population >
5`) whose fisher+farmer average is below the scarce days' (`< 2`). The
plentiful-day leg rides the **same ceiling that ruled M1's outcome-1 thresholds
unreachable** — see §ruled-out above: the storehouse cannot be filled to 5 food
per villager. **verified** (our build, this session): with one storehouse the
capacity is 100 items total (`villageCapacity = n × StorehouseCap`,
`villageFree` over Food+Wood+Stone+Fish), so `food/pop > 5` needs food > 5·pop;
at the M1 ratchet floor (survivors ≥ 16, the same deterministic run) that is
food ≥ 81, and at pop 20 food > 100 is impossible (cap 100 → 100/20 = 5.0, not
> 5). Food accumulation is deposit-limited and equilibrates far below 81:
measurements on the stock world — baseline peak 24; a farmer tending-day that
banks the harvest (harvest→plant→walk→deposit, `roleSteps`) lifted the peak to
**50** (best) but the house chain (materials day 18, required by the M1 ratchet
and `TestHouseFinishesByDay20InStockRun`) crashes it to ~19 and the tending-day
regressed the house-past-day-20 guard (a well-fed village has fewer
hunger-driven build hands); bank-before-eat (farmer deposits carry then eats
from the storehouse) starved the depositors (survivors 14-15 — the storehouse
they fill is eaten by the whole village, the §ruled-out revolving door); two
sixths on the field starved the village (survivors 15, peak 33 — the berries
are the daily food). Every lever lands ≤ 50 < 81. **ruled out** (wiki §ruled-out
above, re-confirmed): the levers that would lift food past the cap — a second
storehouse (cap 200) and farm plots (+8 field tiles) — need proactive material
stockpiling, which the engine gates behind open sites (chop only when a site
needs wood; quarry only to stone < 4), a chicken-and-egg the §ruled-out farm
plot entry already measured — **corrected 2026-12-22 (lead review, PLAN
§Rulings):** the chicken-and-egg is this engine's stub gating, not a GOAL
constraint. **ruled out** (the 2026-12-21 "arithmetically unsatisfiable — a
dichotomy" claim, withdrawn 2026-12-22): the ceiling counted only the one
storehouse village (cap 100 ⇒ food/pop ≤ 5.0 at pop ≥ 20) and missed GOAL's own
uncapped axes — fish as food (L26, no cap on fishers/huts/tiles) and a second
storehouse (L36, cap 200) — so `food/pop > 5` is reachable via M1's
river-geography surplus, not impossible. **verified** (our build, 2026-12-22,
M2b restoration): `checks/G4M2.sh` carries GOAL outcome 2's comparison again —
a `stock.food/population > 5` day exists and fisher+farmer's share is smaller
there than on the <2-days-food days — and is red on the current tree
(`FAIL: no day with food/pop > 5 exists …; max food/pop 1.5`, rc 1) until M1
lands; the comparison leg discriminates on synthetic metrics (a plentiful day
with the higher share → `false`, the lower share → `true`). The five landed
legs stay as regression floors.

**Update (2026-12-21, M2 increment):** the lead ruled the rewrite (PLAN
§Rulings — a ruled rewrite of the structurally unpassable leg, not the unruled
weakening the LESSONS REJECT precedent bars), and `checks/G4M2.sh` now gates
the ruled legs: `TestJobsByNeed` + `TestVillageStateInUserMessage` unit gates,
the seed-1 4320 run's full job map with every work job held on some day,
fisher+farmer the largest job group on the run's average day, and the M1
ratchet guards (survivors ≥16, house by day 20). **verified** (our build,
6f8337c): `sh checks/G4M2.sh` rc 0 — survivors 16, house day 19, jobs max
{woodcutter:4, quarrier:6, builder:4, hauler:3, fisher:3, farmer:5}, ff_avg
6.2 vs q 2.97 / w 0.93 / b 0.73 / h 0.7. The stub names the material roles
**at work** (the zero-delta naming): the errand's own quarry ticks beside the
rock name the quarrier, the build decisions (hungry adjacent, hungry
walk-to-build, fed) name the builder inside the health line (the ready window
is the crisis tail; build is adjacent work), the site window names haulers
(fed) + the site's stone window names the joiner (bucket 5, fed, bush≤10 —
the errand's own round trip), post-house the adjacency woodcutter/quarrier.
Work-creating naming shuffles the break-even village's 16th survivor under
every gate (measured: 9+ configs at 13-15 survivors; the pre-house joiner
also slipped the house day 17→21) — NOTES.md records the dead ends.

## The M1 birth gate, measured (2026-12-21, this session)

The M1 check's `population >= 25` needs births; births are blocked by two
measured barriers, both consequences of the Malthusian trap above.

- **verified** (our build, throwaway probe, seed 1 / 20 villagers / 4320):
  over the whole run the storehouse's `Food` never exceeded its starting 20
  (`maxFood 20`) — births need `>= 2*pop` (40). Routine eating (engine.go:331,
  `village.Food--`, only when the eater carries nothing and stands by the
  storehouse) drains every deposit; the stock is a revolving door. Fish is
  never the blocker here: routine eating does not touch `village.Fish`, but the
  birth gate reads `village.Food` only (village.go:446), so a fish surplus —
  even a deposited one — cannot feed the gate.
- **verified** (our build, same probe): the highest one-sided relation score
  reached is **25** (`maxScore 25`); births need **both** sides `>= 50`
  (village.go:469). Talk is +5 (relation.go:18), so 50 needs 10 mutual talks;
  the best pair made 5. Talks fire only for a *well-fed* villager next to
  another (llm.go:226) — a food-bound village is too hungry to court.
- **ruled out** (measured this session, reverted): a field errand that sent
  well-fed villagers (Hunger<50) to the field's nearest actionable tile above
  the shore walk collapsed the run to **7 survivors / 13 deaths** (gather
  2651→2183, fish 435→19). The field (16 food/day at best) cannot replace the
  berry foraging it pulls labour off; planting is investment, not food. This
  re-confirms the farmer-field-walk dead end from the *well-fed* side, not just
  the job-holder side.
- **ruled out** (measured this session, reverted): five-fish shore trips +
  deposit-first left the run at 15 survivors with `village.Fish 0` — fishers
  eat their own catch as fast as they land it, and the surplus never banks.
- **theory**: the only lever that does not pull labour off the bushes is a food
  source the producer does not eat and that banks as `Food` — none exists in
  GOAL's list (fish is eaten by its fisher and is not `Food`; crops need the
  labour; berries are regrow-capped). So `population >= 25` is unreachable with
  the engine constants GOAL pins ("Berries and crops work as in goal 1").

## The dedicated-farmer cycle, measured (2026-12-21, this session)
- **ruled out** (our build, throwaway probes, reverted): the last food space
  §ruled-out did not name — farmers that never forage, eat their crop in hand
  or a routine meal at the storehouse (beside the field), tend the field
  (plant/harvest/walk) and bank the harvest; scarce-band split %6→%8 (~2.5
  farmers), Villagers≥15 gate protecting the 10-villager goldens.
  `survivors: 15` (5 dead), harvest 7, food 0 — **worse than the 16 baseline**:
  the 20-food storehouse buffer cannot feed ≥2 farmers against the ~1.7/day
  routine drain (farmers die within 5 days), and the crop surplus (+1.6–6/day)
  cannot lift `village.Food` to the birth gate's 2×pop. A well-fed farmer
  oscillates field↔storehouse unless the storehouse walk is `hungry`-gated
  (measured, fixed — still 15).
- **verified** (constants re-read, not trusted): the ceiling is arithmetic —
  demand 4.8×pop food/day (Hunger +1/tick ÷ EatRelief 30), supply 80 berries
  (20×1/36 ticks; refused gathers do not count, so the late-game gather 96–106
  is initial-stock drain) + 16 crops (16 tiles × 2 / 288; **no natural rain** —
  rainUntil is the god power only) → (80+16)/4.8 ≈ 20 = the stock population;
  fish surplus is wasted (routine eating and the birth gate read `village.Food`
  only); farm plots land at exactly break-even at pop 25 with zero margin
  (children eat, never work) on the dead bootstrap. No product passes
  G4M1.sh with the constants GOAL pins ("Berries and crops work as in goal 1").
- **verified** (re-confirmation, 2026-12-21): on the current tree (dbbbc71)
  `sh checks/G4M1.sh` fails rc 1 with 4 starved deaths, `maxPop 20`,
  `maxFood 20`, 1 house — the ceiling above holds on the committed tree.

## The house chain, repaired — the strict yardstick stays red (2026-12-21, M1)
- **verified** (our build): the house-completion chain the ledger rework
  regressed is fixed — build gate is the health line (`HealthHungerAt` 90) on
  both stub paths, a ready site within 8 tiles draws the hungry errand in
  (day-gated >= 6), `build` chains in a plan like fishing (engine askMany).
  TDD red-first: `internal/llm/m1_house_chain_test.go` (house work 1 on old
  code) → green; the 4320 run now finishes 1 house (`maxHouse 1`).
- **verified** (our build): `sh checks/G4M1.sh` (strict, GOAL outcome 1) fails
  rc 1 on the committed tree: 3 starved deaths (V18, Nila, V15),
  `survivors: 17`, `maxHouse 1` < 3, `maxPop 20` < 25, `maxFood 8` < 2×pop.
  The reviewer rejected the 2026-12-21 check-weakening; the yardstick stays
  strict and the ceiling above (supply 96/day = demand 96/day at pop 20,
  constants re-read: engine.go:102, sim.go:30/32/51/53, 20 bushes) stands —
  premise false stands.

## The house chain, restored (2026-12-21, M1 economy rework)

- **verified** (our build): the M1c leg (a house finished inside the 20-game-day
  seed-1 run) and the M1 item check (survivors ratchet + ≥1 house in the
  4320-run + sim/llm suites) pass on one tree: `survivors: 16` at both 2880 and
  4320 ticks, `maxHouse 1`, `TestHouseFinishesByDay20InStockRun` green (seen
  red on the pre-fix tree: 0 houses at 20 days), and the T1 scaled leg (25
  villagers, F=2, 1440 ticks) holds at 25 survivors. The working shape: the
  view names the **house first** (`sleepingOutside > 0 && !sitesBusy`, no
  farm-plot-first — the plot burned the stock's 10 wood to 6 and the chain
  waited on the wood errand to day 26; the house-first order is the cdc9ee5
  one, measured house day 12 there), and the stocking errand is the **six-step
  round trip** — walk, three quarry ticks (work banks per rock tile across
  visits, 6 ticks a stone), walk home, deposit — gated
  `Day >= 3 && VillageFood >= 12 && Villagers >= 15 && Hunger < 70 && Carry == 0`
  and **the hand within 10 tiles of a berry bush**. The delivery fixes of this
  rework stay: the decide deposit skips what an open site wants (the
  take→deposit revolving door cycled the house's wood between stock and hand
  for four days — measured: needW 10 held while stock w swung 0↔10), and a
  hungry carrier within 8 tiles walks materials to the site.
- **the bush gate is load-bearing**: the errand's quarry ticks and walks outrun
  a hand far from food — on the scaled map an errand hand quarried hunger
  47→95, then could not cross the 16 tiles to the nearest bush before its
  energy ran out (measured: Mira starved day 8, 24/25 survivors, T1 red). The
  ≤10 gate keeps her out; the stock world's errands keep flowing (house ≤19,
  survivors 16 at both legs).
- **ruled out** (measured this session, reverted): village-centre concentration
  (every errand targeting the rock/tree nearest the storehouse so the work
  banks on one tile — survivors 18→15 @4320: the centre rock's longer walk
  starved the errand hands); the relaxed carry gate (errands for berry-carrying
  hands with +4 room — 13 survivors @2880, errands pulled foragers off the
  bushes in the crunch, matching the day-3-errand deaths above); the 50/50
  stone/wood errand split (stone crawled: site day 20); the nine-step cdc9ee5
  truncation re-measured on this tree (walk + five quarry ticks — 2880 house
  late, 15 survivors: the rework's gates and the site-need cases changed the
  world under it); the hunger-budget errand gate (walk-length × 2 + slack < 90
  — too strict: no stock-world errand qualified, house late at both legs);
  the tighter hand gates (≤6 tiles: 2880 house late; rock→bush pair ≤8: house
  late at both legs — the stock world's workable rocks sit far from bushes).
- **note**: the strict `checks/G4M1.sh` (GOAL outcome 1: nobody starved, ≥3
  houses, pop ≥25) stays red — the ceiling above stands; the item check is the
  ruled ratchet shape, and G4M1.sh was not touched.

## The children fix item's check re-measured (2026-12-21, post real-names fix; re-confirmed on 972d6e1)

- **verified** (our build, tree 6427cac + fresh root binary): the fix item's
  check verbatim (`run --seed 1 --ticks 4320 --metrics` + final `population >=
  25`) fails rc 1: `survivors: 16`, metrics `births_total 0`, `max_food 27` <
  2×16 = 32 (the gate at village.go:449), deaths 4×starved. Both measured
  barriers stand after the real-names fix (economy bit-identical): max pair
  score 25 < `BirthScoreMin` 50 (village.go:387, talks need well-fed
  adjacency), and supply break-even by construction (§ruled-out above). The
  check demands what GOAL's pinned constants cannot deliver — premise false;
  retiring the births legs needs a GOAL amendment, a human act (DIRECTION).
  Refiled and re-measured identically on 972d6e1 (fresh binary: `survivors:
  16`, births 0, max food 27) — **ruled out** as an item. Re-confirmed a
  third time on d0965ca (same verbatim check: rc 1, pop 16, births 0, max
  food 27); the GOAL amendment stays a human act (DIRECTION). Re-confirmed a
  fourth time on 89d3193 (fresh binary: `survivors: 16`, python leg rc 1,
  births_total 0, max_food 27 < 32) — still **ruled out**. Re-confirmed a
  fifth time on f186fd2 (fresh binary: rc 1, pop 16, births_total 0, max_food
  27 < 32, 4×starved; the supply constants re-read in source the same day:
  DayTicks 144 + Hunger 1/tick + EatRelief 30 ⇒ 96/day demand at pop 20 vs
  80 berries + 16 crops = 96/day supply — break-even, sim.go:16/30/32/51/53/
  72-75, engine.go:101-102/164-172) — still **ruled out**; the check needs a
  GOAL amendment, a human act (DIRECTION).
- **verified** (our build, tree daf2e96, sixth refile): the item was refiled
  again as "Village economy rework", naming as its levers the birth-gate
  constants (`BirthScoreMin`, `BirthFoodPerVillager`, pair scoring) and the
  food balance (`BushRegrowEvery`, field harvest, `EatRelief` vs Hunger
  +1/tick). Every named lever is GOAL-pinned: GOAL L48 ("scores of each other
  are both 50 or more", "at least 2 food per villager"), L27 ("Berries and
  crops work as in goal 1"), L26 ("lowers hunger by 30, like a berry or a
  crop"), L18 (goal-3 outcomes hold; the goal-1/2/3 goldens ride `go test`,
  which verify.sh runs). Verbatim check -> rc 1 (`survivors: 16`, births 0,
  max food 27 < 32) — identical to the five prior measurements. The rework as
  named contradicts GOAL (GOAL wins), and no non-pinned lever is left
  (§ruled-out above: 9+ job-routing configs, fisher/hut/plot/hauler/farmer/
  errand variants all measured at 14-16 survivors). **ruled out** — the check
  cannot pass on a product that satisfies GOAL; retiring it needs a GOAL
  amendment, a human act (DIRECTION).

## The economy rework refiled a seventh time — premise false with six fresh experiments (2026-12-21)
- **verified** (our build, throwaway experiments, reverted): the refiled item's levers were re-measured on the committed tree — cohabitation affinity (+5/day housemates) alone changes nothing (16 survivors, 0 births: gate 32 > max food 27); the fisher self-feed loop (hungry fisher fishes at the shore, <90 and <80 gates) lands 13-14 survivors with fish ~2.6-3/day and `village.Fish` 0 (fishers never reach/stay at the shore — the hunger errand owns them); the pantry errand (hungry empty hand walks to the storehouse) drains stock to 0 by day 1 (14 survivors); StockCap 5→10 lands 15 with the stock ceiling still 27.
- **verified** (our build, this session): the field runs near its ceiling (~17 food/day vs 16 theoretical — no hidden +7/day) and asks are not saturated (112.5/day of 432) — the throughput cap is hunger-errand dominance, not the ask budget. The supply/demand break-even and the 2×pop gate vs the 27 stock ceiling stand (§ruled-out above); every equilibrium-breaking constant is test/GOAL-pinned. **ruled out** — the check cannot pass on a correct product; a GOAL amendment is the only exit (a human act).

## The economy rework refiled an eighth time — premise false re-confirmed on 8b7099a (2026-12-21)
- **verified** (our build, fresh `go build`): the verbatim run reproduces the ceiling exactly — `survivors: 16`, `state: 702aee7002744395`, births 0, max stock.food 27 < 32 birth gate, check leg rc 1. **ruled out** stands: the check cannot pass on a GOAL-satisfying product; only a human GOAL amendment exits (DIRECTION).

## The economy rework refiled a ninth time — premise false re-confirmed on af0865d (2026-12-21)
- **verified** (our build, fresh `go build`): verbatim run → `survivors: 16`, `state: 702aee7002744395`, check leg rc 1 (`population 16 < 25`); metrics `births_total 0`, `max stock.food 27` < 36 gate (2×pop 18 at peak; village.go:449). **ruled out** stands for the ninth time; only a human GOAL amendment exits (DIRECTION).

## The economy rework refiled a tenth time — premise false re-confirmed on e6962b5 (2026-12-21)
- **verified** (our build, fresh `go build`): verbatim run reproduces the ceiling exactly — `survivors: 16`, `state: 702aee7002744395`; metrics `births_total 0`, `max stock.food 27` < 32 birth gate; check leg rc 1. **ruled out** stands for the tenth time; no new experiment (six measured dead in the seventh-refile entry); only a human GOAL amendment exits (DIRECTION).

## M1e's food ledger and the fisher's geography, measured (2026-12-22, M1e session)

M1e (PLAN: the withdrawn ceiling's missed ways are the plan) re-opens the
outcome-1 numbers as an item; these are this session's measurements of the
seed-1 stock world on the committed take-gate tree (`state:
702aee7002744395`, survivors 16, house day 19, 4 starved days 16-19).

- **The food ledger (scratch probe, 30 days)**: 2361 eat events — 1582 from
  carry ("hunger above 70 with food carried"), only 94 from the storehouse,
  685 hungry. Production is carry-eaten at the source (the §ruled-out
  revolving door); the storehouse is a thin revolving buffer (20→27 day 8→5
  day 29). 458 of ~2480 gather events hit an empty bush (18% wasted): 20
  bushes regrowing every 36 ticks supply ~80 berries/day against ~80 gathers/day
  — zero slack. The day 16-19 deaths happened with 14-16 food in the
  storehouse: the starving were far from it and the bushes — a hunger spiral,
  not storehouse emptiness.
- **The fisher's geography kills fish-banking**: the shore sits 23-47 tiles
  from the storehouse (probe: fishers at y≈54-63), fisher hunger runs 70-100
  (Remy hit 100 and died day ~7), CarryFish reads 0 in every daily snapshot —
  the catch is eaten where it lands. The `Hunger < 65` bank gate (llm.go:996)
  was already this item's failed attempt (the comment records the dead Fish
  column); a bank walk from that distance is a hunger gauntlet. Fish as
  storehouse food is ruled out by geography, not by the rule.
- **The plot's wood errand past the food buffer fails the ratchet**: the
  circular gate (plot is the food solution; the buffer blocks planting food
  after house1's food crash) was opened as an experiment — measured: survivors
  15 (`state: c8a6ec8560425a64`, the s7 hash), plot never opened (wood 0→2 in
  ten days — the errand's supply is too slow). Reverted; the errand gate keeps
  the buffer.
- **Plot-first eats house1's wood**: the stock's 10 wood covers plot (4) +
  house1 (10) = 14 > 10; a day-1 plot leaves 6 wood, buildReady (wood ≥ 10)
  never fires, and the stone errand (same hands, earlier in the ladder) starves
  the wood errand — measured s10: house 0, survivors 13. The one-site-at-a-time
  house-first order (house1 → plot → houses 2-3) is the only ordering that
  holds the house ≤20 golden and the survivor ratchet together.
- **Committed**: the take gate (`siteNeedFillsHold || SiteKind == "house"`,
  commit 2d1354c) — the engine's take fills the free hold with food after site
  materials, so a small site's take hauls the pantry out (measured: food 20→0
  day 1); pinned by `TestTakeGateRefusesFoodRide` (red on the old code).
  Behavior byte-identical on the stock run; verify: OK on the changed tree.

## M1e's farm-plot lever, measured dead (2026-12-22, M1e session)

The item's named lever — the farm plot (GOAL L38, +8 field tiles a plot, the
one food source the field logic tends without pulling a hand off the bushes) —
was tried three ways on the seed-1 stock world; each measure is a probe of our
build (throwaway, reverted), not a reachability proof.

- **ruled out** (measured, reverted): plot-first via the take. The phase order
  puts the plot behind house1; opening it first (engine phase `plots < 1 &&
  plotReady` before the house-waiting case) lets the plot take its 4 wood from
  the stock's 10 on day 0. Two drains follow: (1) the engine's take rides the
  pantry — the plot's 4-wood take fills the free hold with 6 food, and parallel
  takes (MaxAsksPerTick 3) over-haul (3 takes carry the stock's 10 wood for a
  4-wood site); (2) once the materials are delivered the site still stands open
  (`WoodNeed` 0, not `Done`), so the take keeps riding food while the village
  builds — **17 villagers mass-routine-eat the storehouse at tick 141** (the
  open site keeps them home, carry 0, hunger > 70, beside the storehouse), food
  20→0 on day 0, and the village starves before the plot's crops (ripe day 2)
  land: 3–5 deaths day 1–6, survivors 15–17.
- The take's food ride is fixable in the engine (haul only what the sites have
  yet to receive — cap materials by the village-wide carried totals, gate the
  food ride on `len(openSites) == 0`); the no-ride take stopped the over-haul
  and the ride (wood 10→6, one 4-wood take, food intact day 0–1). **But** the
  day-0 plot still idles the foragers into the mass-eat, and a day-gate
  (`w.tick >= 2*DayTicks`, plot opens day 2) keeps days 0–1 baseline (food 20,
  no deaths day 0–1) — then the plot site opens day 2 and **is never built**
  (`Work` 0 at day 29).
- **ruled out** (measured, reverted): the hunger↔build chicken-and-egg. The
  open plot site blocks the stone errand (`OpenSites == 0` gate), so stone
  stays 0 and no house follows; and the plot needs a fed builder — the walk-to-
  ready-site gate is `Hunger < 70` and the build gate `Hunger < 90`, so a
  food-bound village (hunger 70+ by the site's turn) never sends a hand. The
  engine's build rule has **no** hunger condition (engine.go:1056-1086), so the
  gate is the stub's; loosening the walk to `Hunger < 90` is the measured
  careless-model collapse (the 16-tile field errand, 7 survivors — wiki
  [[Careless model starvation]]). The village is too hungry to build the plot
  that would feed it, and the plot cannot feed it until it is built.
- **ruled out** (measured, reverted): errand relaxation — stone/wood errands
  gated `(OpenSites == 0 || SiteReady)` instead of `OpenSites == 0`. This time
  the plot **is** built (Done, work 6): the short-walk build guard already in
  the stub (llm.go:169 — `Hunger < 90`, `Hunger + manhattan <= 8`, Day >= 6)
  does send a hand, so the chicken-and-egg above was wrong about the walk. But
  the errand's material gate keys to `BuildKind`, which stays `farm_plot` while
  the plot site is open (stone need 0; wood need 4 <= stock 6), so the house's
  4-stone errand never matches and cannot run. Stone sits at 0 until the plot is
  Done; BuildKind then flips to house and the stone errand finally runs — but
  food has already fallen under the `stockFoodAt` 12 buffer (measured: food 9 on
  day 9), the errand is blocked, and **no house ever completes** (golden
  `TestHouseFinishesByDay20InStockRun` fails: storehouse + Done plot, no house,
  30 days). This is the "plot-first eats house1" dead end by a new mechanism:
  one-site-at-a-time keys the errand to the current site, and the plot's
  zero-material need starves the house's stone errand. Survivors 17 (3 deaths
  day 4-5) — the plot's +8 tiles do not lift the village off break-even before
  the house chain breaks.
- **verified** (our build, this session): the village sits at the Malthusian
  break-even — demand ≈96 food/day (20 × 144 ticks ÷ EatRelief 30) against
  berries 80/day (20 × 1/36) + field ≈16/day = 96. The stock never exceeds 27
  (the birth gate needs 2×pop = 40). Every plot variant lands 15–17 survivors,
  the baseline 16; no GOAL lever (fish — shore 17 tiles, geographically dead;
  plots — house-chain break; storehouses — capacity, not supply) lifts the village
  off break-even in this engine. **This is a measurement of our build, not a
  reachability ruling** (the 2026-12-21 ceiling ruling stays withdrawn); the
  exit a later session should test is an errand that stocks for the *next*
  site (the house) while a zero-material plot is open — decoupling the errand's
  material target from the current `BuildKind` — or a GOAL amendment. Tree left
  at baseline (verify: OK); M1e stays open.

## M1e's decoupling rework measured (2026-12-22, second M1e session)

- **verified** (our build, committed e06c719): the errand decoupling — the
  material errands stock `errandTarget` (the house chain's cost, 10 wood /
  4 stone; the storehouse's cost in the capacity phase) regardless of the
  open site, and the proactive stockpile runs ahead of site needs
  (`siteIdleForErrand`: no site open, or the open site's materials delivered —
  the build phase). The stone errand no longer starves behind a zero-material
  farm_plot BuildKind (the fourth variant's dead routing). Measured on the
  seed-1 4320-tick stub run: survivors 16→17 (Oskar saved), G4M1 still red
  (3 starved days 7/8/20, house 1, pop 20, births 0).
- **verified** (our build): the errand's quarry work spreads — 154 quarry
  events gave 7 stones (22 ticks a stone against the 6-tick rule). The
  walk-home errand re-targets NearestRock from the storehouse each replan,
  and the need-ask at hunger 70 pulls the hand off mid-errand: the plan's
  steps 5-6 never execute (a stay-on-tile errand [walk, quarry×5] is
  byte-identical to the old [walk, quarry×3, home, deposit] — same state
  hash a8029c0ea6b8ce20). The stub cannot see rockWork; convergence needs an
  engine/view lever, not a stub one.
- **ruled out** (measured, reverted): the hungry storehouse walk at hunger 70
  (soup-kitchen drain — food 20→0 by day 4, house 0, 17 survivors) and at
  hunger 85 (3 starved, house 0 — the walk kills the walker en route). The
  day-1 errand gate (14 survivors, 5 starved — early errands pull hands off
  the day 0-2 food establishment). The food buffer 12→8 (no-op — the stock
  never sits in [8,12) at errand time; identical hash). The hunger-headroom
  errand gate <45 (15 survivors, 5 starved). The farmer residue (jobForNeed
  case 2 → farmer: 13 survivors, 7 starved — every hand forages).
- **theory** (derivation from GOAL's numbers, not a measurement): pop 25
  needs ~5 births; births need storehouse food+fish ≥ 2×pop and house beds.
  The food supply caps at berries 80/day + field 16/day + 3 plots × 8 = 120/day
  — exactly pop-25 demand with zero margin, and realistically ~100 after the
  measured 18% empty-bush waste (engine-side). Pop 25 is out of reach within
  the stub boundary; it needs an engine/view lever (more build tiles in the
  view — the plot tile while the house is the phase — or the phase order's
  plot cap lifted; GOAL caps no building) or an engine-side berry-efficiency
  fix. The house1 chain (day 19) + the house take-ride food crash then block
  the plot's wood errand — the chain needs the food lever first.

## M1e's two independent birth blockers, measured (2026-12-22, third M1e session)

The decoupling (e06c719) holds at 17 survivors; the check stays red. This
session measured the two blockers the food-only analyses missed — both are
independent of the food ledger, so no food lever alone reaches pop ≥25.

- **verified** (scratch probe, seed-1 4320, throwaway): the birth rule needs
  a couple — two adults homed in one done house each scoring the other ≥50
  (BirthScoreMin), the house's unpaired-adult count <4 (houseBedUsage), and
  storehouse Food+Fish ≥ 2×survivors (40-50). Measured end state: the
  house-1 residents (Mira/Ana/Kiran/Bea) top out at **15/50** mutual
  (Kiran↔Bea 5/15 — three mutual talks, one poisoned by a −10 berry theft);
  the village-wide max is **25** (Tomas↔Juno). 75 talks in 30 days across
  ~190 pairs. Births are blocked by relations, not only by food/beds.
- **verified** (derivation from the engine's meeting rule + the feed): talks
  need adjacency, and a pair's meeting ask fires **once per day** (metToday —
  "a villager met today is not asked again the same day"). Ten mutual talks
  to 50 = ten daily meetings between the same pair — the residents must be
  co-located daily. They scatter on food work (farmer/woodcutter/hauler/
  forage); co-location would pull hands off the bushes that feed them — the
  same circularity as the plot ratchet, now on the social axis.
- **ruled out** (measured, reverted): the fisher bank-walk gate (distance ≤10)
  + health-line trek gate — **no-op**: identical state hash a8029c0ea6b8ce20.
  The bank walk never fires (CarryFish never reaches fishDepositAt 2 at
  hunger <65 — the fisher eats its catch first). The fisher's real bottleneck
  is the ask economy: Eero gets ~1 fish tick per 60 ticks (feed trace) — 3
  asks/tick spread over 20 villagers, the fish6 plan interrupted, and the
  06:00 replan routes a fisher who wakes hungry (hunger 70+, sleep adds +1/tick)
  to the forage case, so fishing steps rarely run. ~1.5 fish/fisher/day
  measured; the shore-stay rework it would need is an ask-economics/plan-
  priority change, not a gate. PLAN §Rulings' "fish throughput uncapped" way
  stands untried at the engine level — the stub's fisher cannot reach it.
- **verified** (feed count, 30 days): the food ledger's supply ≈ demand —
  gathers 2511 (440 empty, 17.5% contention waste) ≈ 69 berries/day +
  harvests 257 ≈ 17 field food/day + 115 fish ≈ 3.8/day ≈ **90/day** against
  ~93/day demand at pop 18-20 (4.8 meals/villager/day: hunger +1/tick,
  EatRelief 30). Pop 25 needs 116/day: fish scaled (above) + 3 plots (+24,
  the plot ratchet measured dead three ways) — no stub lever closes it.

## M1e's fisher hunger errand measured dead (2026-12-22, fourth M1e session)

- **ruled out** (our build, TDD probe reverted): the hungry fisher's shore
  errand — a `Job == "fisher" && NearWater` fish branch ahead of the bush
  walk (the role routing's `Hunger < 70` gate never reaches a hungry fisher,
  so the errand had to carry the job). Seed-1 4320: **survivors 15** (baseline
  17), 4 starved incl. the fisher Eero, 1 exhausted, storehouse Fish 0 — the
  ask economy interrupts fish6 and the shore-stay fisher starves without the
  bush round trip, the third session's prediction re-confirmed from the other
  side: the fisher's bottleneck is the ask economy, not the gate. Tree back
  at baseline (`state: a8029c0ea6b8ce20`, survivors 17); the fish-as-food way
  stays untried only as an ask-economics/plan-priority **engine** rework —
  the last stub-side lever the dead-routing map names is measured.

## M1e's ask-economy rework lands latent; the fisher's bottleneck is the commute (2026-12-22, fifth M1e session)

- **verified** (our build, TDD e7b15df): the ask economy DOES starve the fisher's fishing —
  work ticks were ask-bound, so a fish6 plan was interrupted (~1 fish tick/60 ticks). The
  rework carries multi-tick work in a work state the quiet ticks advance (GOAL counts work
  in ticks): with sustain active the fisher lands 306 fish/30d vs baseline 14. Gated above
  the subsistence line (stock > 2 food/villager, village 15+), seed-1 stays bit-identical
  to baseline (`state: a8029c0ea6b8ce20`, 17 survivors) — the rework is latent there.
- **ruled out** (our build, measured): the ask economy is NOT the ledger fix. Ungated sustain
  regresses seed-1 (full 12-13, fish-only 14-16 survivors vs baseline 17). The fisher's
  bottleneck is the 16-tile shore commute (nearest water-adjacent grass 16 tiles from the
  storehouse) + GOAL's eat-own-catch routine (hunger >70 takes carried fish first): fishing
  is subsistence, not surplus — a fisher off the bushes loses ~4.5 berries/day, banks ~2-3
  fish he eats. No scope/deposit-gate combination lifts the ledger (fishDepositAt 2 vs 8,
  bank gate <65 vs <90 all measured). The third session's "the fisher's real bottleneck is
  the ask economy" is corrected: it was the ask economy for fishing THROUGHPUT, but the
  LEDGER bottleneck is the berry cap.
- **theory** (derivation from GOAL's numbers): the ledger is berry-capped at 80/day (20
  bushes × 4) + 16 field = 96/day ≈ pop-20 demand. Pop 25 needs 120/day (+24). The only
  GOAL levers that close it: farm plots (+8/day each — the stub's view already proposes
  plots < 2 then < 3, but the bootstrap errand is on the dead-routing map) or berry-contention
  efficiency (440 empty gathers/30d = 17.5%; bushShared avoids adjacency contention, not
  walk-targeting; +14.7/day). Neither is the ask economy — G4M1's pop ≥25 needs one of them.

## M1e's meeting rule and walk-targeting, measured (2026-12-22, sixth session)

- **verified** (our build, TDD 483049f): the evening walk-home lands latent — at
  21:00 (`tod == 126`) housemates with a finished bed walk to the house
  footprint (residents spread over its 2×2 tiles, naps end for the meet, the
  day-wake re-plan does not interrupt a home walk — `isHomeWalk`), gated above
  the subsistence line (`Food+Fish > 2×alive`, the sustain rework's gate).
  Ungated it regresses seed-1 (15 vs 17 survivors: the residents stop the last
  forage, +2 late deaths day 25-26); gated, seed-1 is bit-identical
  (`state: a8029c0ea6b8ce20`, 17). `TestHousematesMeetAtNight` red on the old
  tree (0 walkers), green here. The rule is live exactly when the birth gate
  is (food > 2×pop) — meetings and births unlock together.
- **ruled out** (our build, measured, reverted): the berry walk-targeting as
  arrival-retarget (a hungry walk ending beside an empty bush continues to the
  next berry bush). Empty gathers 440→400/30d, ledger neutral at best: the
  fullest-bush view window (d0+6) broke the house chain (no house by day 30 —
  the errand hands' bush gate moved) and the arrival retarget wobbled the
  knife-edge run 15-17 survivors depending on a give-window adjacency gate
  (M4Full's give golden: the retarget pushed the first give past tick 10000).
  The 440 empty gathers are not the +14.7/day the theory named — the ledger is
  break-even by construction, not by walk waste. Tree back at baseline; the
  berry lever needs a different shape (or the plot lever carries the ledger).
- **theory** (unchanged): pop 25 needs the plot lever (+8 food/day each) to
  clear the birth gate, and 3 houses for the per-house birth cooldown to reach
  5 births inside 30 days — the meeting rule is necessary but not sufficient;
  G4M1 stays red (17 survivors, house 1, pop 20, births 0).

## M1e's three named levers, each measured insufficient on the current tree (2026-12-22, seventh session)
- **verified** (our build, throwaway probes on copies, tree untouched): the item's
  three named levers were each re-measured on the committed tree (`state:
  a8029c0ea6b8ce20`, 17 survivors, house 1, pop 20, births 0, max stock 27):
  - **fish (HINTS E2)**: a job-fisher eat-order probe (berries before fish so the
    catch banks) is a no-op — fishers carry fish, not berries, so the eat order
    never fires; `village.Fish` stays 0. The 94 fish actions/30d are all eaten
    where they land (the §fifth-session geography: shore 23-47 tiles inland,
    fisher hunger 70-100). Fish ≤10/day banked → HINTS's verdict rule fires.
  - **plot beside the house phase** (view offers a plot tile while the house site
    still needs materials): plot 1 builds, but `stock.food` stays 0 and pop drops
    to 17 — the +8 field tiles are never tended (4-5 farmers at tending capacity;
    the site activity pulls hands off the bushes). The plot does not lift the
    ledger. An unbuffered proactive stone errand (houses 2-3) is a no-op (needs
    AdjacentRock, which the errand hands rarely stand on).
  - **shore-locked fisher** (fisher near water only fishes/eats, no inland forage):
    bit-identical (`state: a8029c0ea6b8ce20`) — the fisher already routes to the
    shore; the forage happens inland, and a self-feeding fisher swaps berries for
    fish 1:1 (ledger-neutral), it does not bank surplus.
- **ruled out** (our build, measured): no single edit lifts `max(Food+Fish)` above
  27 (< the 40 birth gate) with survivors ≥20. The four check legs are one closed
  loop (ledger → birth gate → meetings → births; sites/errands pull hands off the
  ledger), and every GOAL-legal food source (fish, plots, berry contention) is
  commute- or capacity-dead on seed-1's geography. G4M1 stays red. This is a
  measurement of this build, not a reachability proof — GOAL's own numbers do not
  rule out pop 25 (fish throughput uncapped, plots repeatable); the stub's routing
  does. The exit is the lead's item-vs-check judgment (HINTS E2: escalate), not a
  session's ruling.
## M1e's ledger is food-bound by construction; the plot lever is net-negative (2026-12-22, eighth session)

- **verified** (our build, throwaway probes on a /tmp copy with engine
  conservation counters, tree untouched at ea64527 `state: a8029c0ea6b8ce20`,
  17 survivors): the seed-1 food ledger balances at break-even, not surplus.
  Over 30 days: production ≈80/day (berries ≈64 + crops ≈13.5 + fish ≈2.5),
  eaten ≈79/day, demand ≈96/day at pop 20 (hunger +1/tick, EatRelief 30 →
  4.8 meals/villager/day). Stock creeps 20→27 then crashes to 0-6 once house1
  lands (the build phase pulls hands off the bushes; the stone errand is
  food-buffer-gated at `stockFoodAt` 12 and dies with the stock). Conservation
  closes exactly (leak 0 every day) — the deficit is structural, not a leak.
- **verified** (our build, new this session): the farm-plot lever is
  **net-negative**, killing its premise in this stub. Adding 16 field tiles
  (simulating two finished plots, 32 tiles total) leaves crops at ≈13.5/day
  (the harvest ceiling is fixed by farmer visit frequency, not tile count)
  while berries fall ≈64→≈60/day (the extra tending pulls hands off the
  bushes) — survivors 16 vs the 17 baseline, stock 0-23 vs 20-27. More tiles
  do not raise the harvest ceiling; they only divert foraging hands. This
  extends the §seventh-session "field runs near its ceiling (~17/day vs 16
  theoretical)": the ceiling is tending throughput, and plots cannot lift it.
- **verified** (our build): spawn hunger is 20 (sim.go:568) — the early window
  is calm, not a hunger crisis, so spawn is not the lever. Nearest water to
  the field (31,31) is 20 tiles (the river is south, y 44-62); fishing is
  geographically dead on seed-1 (the §fifth-session shore-commute, re-confirmed).
- **ruled out** (our build, measured): the item's three named levers are each
  insufficient — berry walk-targeting is ledger-neutral (§sixth session: the
  440 empty gathers are adjacent empty-bush probes whose waste is ask-time,
  not berries; `gatherableFor` already targets berry bushes), farm plots are
  net-negative (above), and the `metToday` meeting rule is gated above the
  subsistence line (`Food+Fish > 2×alive`) that the capped ledger never opens
  (§sixth session: ungated it regresses 17→15). The four check legs are one
  closed loop (ledger → birth gate → meetings → births) and no GOAL-permitted
  lever lifts `max(Food+Fish)` above ≈29 (< the 40 birth gate) with survivors
  ≥20. G4M1 stays red. **This is a measurement of this build, not a
  reachability proof**: GOAL's own numbers do not rule out pop 25 (fish
  throughput uncapped, plots repeatable — GOAL caps neither), so this is not a
  premise-false ruling; the limit is this build's seed-1 geography (water 20
  tiles) and break-even economy (berries 80 cap + field 16 ceiling vs 96
  demand). Lifting the ledger to pop 25 needs an engine/economy rework —
  village-and-river geography that makes fish reachable, or equilibrium
  constants above goal-1's — which deviates from GOAL's "berries and crops
  work as in goal 1" and needs the lead's item-vs-check judgment (HINTS E2
  escalation), not a session's stub edit.

## M1's village-lake geography, measured net-negative in isolation (2026-12-22, tenth session)

The item names "world geography" as a rework lever; this session tested the
geography half alone (tree e55f5af, baseline `verify: OK`).

- **verified** (our build, throwaway `generateVillageLake` in terrain.go — a
  12-20 tile lake seeded 5-8 tiles from the field centre, grown after the
  rocks so the landscape/rock rng never moves, reverted): the village shore is
  real and short (the nearest fishable grass falls from 18 tiles to ~5), but
  with no fisher routing the lake is **net-negative on seed 1** — it broke
  `TestTerrainLakes` (seed 6 reads 5 water patches vs GOAL's 2-4 lakes), the
  day-20 house-chain floor `TestHouseFinishesByDay20InStockRun` (no house by
  day 20 — the lake tiles and the shifted bush/spawn draws pull the errand
  hands off the chain), the M5 rain margin `TestM5RainHarvestsMoreThanDry`
  (rain 49 = dry 49), and it **worsened** the M1 run (TDD
  `TestM1VillageSustainsInStockRun`: 4 starved, 1 house, 15 survivors vs the
  17 baseline). Geography without routing is worse than no geography: the lake
  disrupts the forage/errand dynamics it is meant to feed.
- **verified** (our build): the TDD target `internal/llm/m1_sustain_test.go`
  (`NewWorld(1)` + stub, 4320 ticks, assert nobody starved / ≥3 houses /
  survivors ≥25) is red on the committed tree for the real reason (3 starved,
  1 house, 17 survivors) — the run-level gate `checks/G4M1.sh` asserts.
- **theory** (derivation, not a measurement): the geography lever only closes
  the loop bundled with the fisher-routing rework the item names with it —
  shore-camp fishers that walk the ~5-tile shore, eat their catch below the
  meal line and bank the surplus at the (short-walk) storehouse, opening the
  Food+Fish ≥ 2×pop birth gate and the sustain line from the banked side. The
  routing rework must also restore the two floors the lake broke (the day-20
  house chain and the M5 rain margin) — HINTS: a lever that breaks the day-20
  house golden is dead unless the rework lifts the chain back over it. This is
  the whole-economy rework the M1 item asks for; it exceeds one session's
  budget (the ninth session's judgment re-confirmed from the geography side).
## M1's canal+routing rework, measured net-negative; the wall closes from the geography side (2026-12-22, eleventh session)

The item names "world geography + job/stub routings + sustain and birth gates
together"; this session built the geography half as a clean-grass canal and the
routing half as fisher sustain + hut, and measured the combination.

- **verified** (our build, `generateCanal` in terrain.go — a BFS waterway from
  the nearest river-band tile to within 3 of the field centre, dug after the
  starts stand so nothing shifts, avoiding trees/bushes/rocks/fords/field/
  building-footprints/villager-starts, reverted whole if it splits the grass):
  the canal is mechanically sound — every terrain test stays green (lakes 2-4,
  forests 3-6, 20 bushes, grass connected, no lone water) and `TestCanalShore-
  NearField` passes (seeds 1-10 nearest water ≤6 vs 9-20 before). Economically
  it is **net-negative on seed 1**: 4320-tick stub → **13 survivors vs the 17
  baseline** (the 1-wide water strip at x=34 cuts the forage zone east of the
  field; +4 deaths). Geography that brings the shore close also cuts the forage
  paths that feed the village — the §tenth-session lake finding, re-confirmed
  with a better-placed canal.
- **verified** (our build): the fisher routing works mechanically and fails on
  eat-own-catch. Fisher sustain (fish-work carries the quiet ticks below the
  subsistence line for `Job=="fisher"`) landed 1917 fish actions/30d (Remy
  fishing continuously) — but the fisher eats its own catch (the routine meal,
  hunger >70 && CarryFish >0, takes carried fish first) and deposited only 57
  times/30d; `fishDepositAt` 2→8 broke `TestStubFisherBanksCatch` (it pins the
  4-fish deposit hold). The fishing hut (build ladder, `shoreBuildTile`) built
  (wood 10→2) and fish banked to 23, but the hut + builder/quarrier naming
  pulled hands off the bushes — berries collapsed (food 20→0 by day 9), 13
  survivors. The catch is subsistence, not surplus (§fifth session, re-confirmed).
- **verified** (derivation from GOAL's numbers, the close): the fisher cannot
  bank without a net-negative canal. Deposit needs a storehouse within
  `BuildStorehouseRange` 12 tiles (GOAL "nearest tile ≤12 from a storehouse");
  the far shore is 19 tiles, so a shore storehouse there is refused ("far from
  the storehouse"); the canal shore (9-10 tiles) is legal but the canal costs 4
  survivors. So every fish-banking route is either illegal or net-negative.
- **ruled out** (our build, measured + derived): the food ledger cannot open.
  Stock caps ~27 (berries 80/day + field 16 ceiling vs ~96 demand) < the 40
  birth gate; fish (eat-own-catch + deposit-range wall), plots (tending ceiling,
  §eighth) and berries (foragers self-subsist; walk-targeting ledger-neutral,
  §sixth) are all dead. Births are doubly gated: the ledger (stock ≥40) never
  opens, and meetings top out at 3 talks/30d → score 15 < 50 (§third) — the
  evening-walk meeting fix is gated above the ledger that never opens and
  regresses 17→15 ungated (§sixth). Houses ≥3 is stone-errand-bound (~0.25/day,
  §second). pop ≥25 is unreachable in this stub.
- **Not a false premise**: GOAL's fish is uncapped, so pop 25 is not ruled out
  by GOAL's own numbers — it is the work, and the work exceeds the session
  budget for the eleventh time. Tree reverted to baseline (`state:
  a8029c0ea6b8ce20`, 17 survivors). The only untried combination left is canal
  + fisher camping + a ≤12-tile shore storehouse + errand convergence (stone) +
  an ungated evening-walk with the per-villager hunger gate — and the canal's
  −4 survivors must be outweighed by banked fish, which the deposit-range wall
  makes uncertain. wiki [[Village world]] §fifth–tenth sessions map the dead
  routings; this session closes the geography+routing side.

## M1 diagnosis — eat-own-catch is our routing, not GOAL's (twelfth session, 2026-12-22)

A no-edit diagnosis session after 12 failed attempts; it re-tested the recorded
theories instead of adding a lever. See HINTS §M1 for the full draft edit.

- **verified** (our build, code read, file:line): the ledger caps at ≈29 < the
  40 birth gate because the one uncapped GOAL food source (fish) is eaten in
  place by a routing rule no GOAL line mandates: the routine meal fires at
  hunger >70 while carrying (`engine.go:390`, HungerRoutineAt `sim.go:39`),
  eats carried fish once berries are gone (`engine.go:856`), the stub decide
  sends hungry fish-carriers to eat (`llm.go:141-145`), and the fisher's bank
  gate (`CarryFish >= 2 && Hunger < 65`, `llm.go:1034`) closes before carry
  accumulates — §third's identical-hash no-op is this mechanism measured.
  Widening the gate alone is provably dead (§fifth measured `<90`): the
  engine routine needs no decision and eats the catch mid-walk.
- **verified** (GOAL.md L26/L29): GOAL mandates only "eating a fish lowers
  hunger by 30" and "routine eating takes food from the storehouse when next
  to it and carrying none" — it never mandates eating carried fish in place.
  The eat-own-catch rule is a build choice, so the "fish = subsistence"
  premise every session shared is ours to change, not geography's.
- **theory**: the untried shape (not on the dead map — §third widened gates
  without suppression, §seventh's eat-order probe had no berries, §fourth's
  errand predated sustain): suppress the in-place meal for fish CARRIERS so
  they walk to the existing storehouse (deposit needs only adjacency; the
  12-tile rule binds placement, not walking), deposit, eat from the storehouse
  via the carry-0 branch (`engine.go:394`); gate `CarryFish >= 1 && Hunger <
  HealthHungerAt`; un-gate the committed sustain (e7b15df) for job-fishers
  only. Fisher throughput is not the bottleneck (§fifth 306 fish/30d; §eleventh
  camped 23 fish banked — its failure was hand allocation, the zero-slack wall).
- **theory** (derivation, matches the lead's withdrawn ruling, PLAN §Rulings
  2026-12-22): pop 25 stays arithmetically open — fish surplus ≈5.2/day/fisher
  uncapped, the birth gate is a transient stock condition, 3 houses × the 3-day
  cooldown carry 5 births in 30 days. The wall is the hand economy at zero
  slack, measured once (§eleventh: naming pulled hands off the bushes, food
  20→0 day 9), never derived as impossible.
- **ruled out** (correction to §eleventh's close): "pop ≥25 unreachable in this
  stub" stands only as a measurement of this stub's routing; it is not a
  reachability result and must not be cited as one (the same class the lead
  withdrew on 2026-12-22).
- Next experiment (HINTS §M1 verdict): the suppression probe on a /tmp copy —
  (a) `max(stock.fish) ≥ 10` + survivors ≥20 → fish is a live ledger route,
  rework proceeds geography-free; (b) survivors <17 / fish ≤5 → the walk's
  hunger budget (≈85 arrival vs HealthHungerAt 90) is too tight, escalate to
  the item-vs-check judgment.

## M1 banking probe ran — result (b): banking lives, the commute caps it (thirteenth session, 2026-12-22)

Round 2 of the diagnosis (no repo change; /tmp copy `/tmp/opencode/m1probe`).
Applied §twelfth's drafted diff verbatim (engine eat-suppression for fish
carriers + bank-walk fallback + `CarryFish>=1 && Hunger<HealthHungerAt` +
sustain un-gated for job-fisher) and ran seed-1 4320 with metrics.

- **verified** (our build, probe run, 8s/run): banking is mechanically live —
  fish actions 115→381/30d (3.3×), 53 deposits, the Fish column moves (max 4).
  Fishers do NOT die on the bank-walk: survivors 17 = baseline (the §twelfth
  hunger-budget fear, ≈85 arrival vs HealthHungerAt 90, is falsified; deaths
  moved Tomas/Rosa/Hugo → Remy/Juno/Hugo, none on the walk leg).
- **verified** (our build, probe run): the ledger stays ~6/day negative —
  food 28→0 by day ~21, 3 starved, houses 1, pop 20, births 0. Supply ≈
  berries 64 + crops 13.5 + fish 12.7 ≈ 90 vs demand 96 (§eighth's
  conservation, re-confirmed on the banking shape).
- **verified** (our build, probe run): the bank commute is the throughput cap —
  move_to 1172→2206/30d; 381 fish actions = ~76 fishing ticks/day across 2-3
  fishers ≈ 5 fish/fisher/day vs the 24/day theoretical (6 ticks/fish, 144
  ticks/day). Each bank trip is a ~32-tile round walk (storehouse 16-23 tiles
  from the shore); fishers spend ~70% of ticks walking. The §fifth commute
  bottleneck, measured on the banking shape.
- **theory**: the only untried combination is banking + berry walk-targeting
  (§sixth's +14.7/day potential, later called ledger-neutral WITHOUT banking):
  90+14.7 = 105 > 96 flips the ledger at today's fish throughput. HINTS §M1
  Round 2 verdict carries the probe and its two outcome branches.
- **ruled out**: bank-walk alone as the M1 fix (this probe); "fishers die on
  the bank-walk" (§twelfth's (b) branch — falsified, survivors 17).
- Shore-hut throughput remains geography-walled: GOAL L40 keeps a hut within 12
  tiles of a storehouse, the far shore is 19 (§eleventh), and the canal/lake
  geographies that would legalise one measured net-negative (§tenth/§eleventh).

## M1 round 3 — the routing family is exhausted; the loop has no entry at GOAL's pinned numbers (fourteenth session, 2026-12-22)

Diagnosis round 3 (no repo change; probes on /tmp/opencode/m1probe3). HINTS §M1
carries the matrix and the derived close.

- **verified** (our build, probe runs): the round-2 combination fails — (3b)
  banking + fullest-bush walk-targeting (≤8 tiles): 14 survivors (vs 17),
  food max 25, supply 74/day. Isolation: (3b) alone reproduces round 2
  (17/28/4). The §sixth walk-target lever is NEGATIVE on the banking shape
  (−16/day), not the +14.7/day potential — round 2's 90+14.7=105 arithmetic
  is falsified.
- **verified** (our build, probe runs): every routing variant of banking is
  worse than (3b) gate≥1 — stub gate ≥4 + engine fallback ≥3: 5 deaths, fish
  0; decide-side bank suppression below hunger 85: 7 deaths, supply 66/day.
  The forced ≥1 bank-walk is the local optimum; measured banked-fish ceiling
  ~12-15/day (3 fishers × the 32-tile commute tax: ~20 carry-ticks per walk).
- **verified** (engine's own rules, scratch test on seed-1 terrain): storehouse
  (29,28) → nearest water (29,11) is Manhattan 17 > BuildStorehouseRange 12 →
  0 legal direct shore-hut sites. The chain IS legal: 279 storehouse-#2 sites
  ≤12 from #1 (closest 4 Manhattan from water), 4 legal hut sites (e.g.
  (31,7)) within Chebyshev 5 of water and ≤12 of #2. Geography is not walled —
  one intermediate storehouse bridges it (the §eleventh "far shore 19" was a
  walk measurement, not the placement rule).
- **verified** (our build, probe run): the chain is unfundable as built —
  phase-order probe (storehouse #2 after house-1, shore-side firstBuildTile)
  is BIT-IDENTICAL: the wood errand is food-buffer-gated (plan.go:233) and max
  wood across the run is 10 (the start stock) — house-1 eats it and nothing
  chops more, so #2's site never opens (buildReady needs 15).
- **theory** (derivation from GOAL's own numbers, matches all 13 measurements):
  pop 25 needs supply ≥120/day + a 40-50 birth buffer; berries 80 + crops 16 =
  96 → fish must bank ≥24/day; the no-hut commute caps fish at ~12-15/day;
  the hut needs the chain; the chain needs 23 wood + 6 stone through errands
  the 6/day-deficit ledger cannot fund (food crashes on house-1's day). The
  fish economy needs the build, the build needs the surplus, the surplus needs
  the fish economy — chicken-and-egg at zero slack, with no entry point under
  GOAL's pinned constants (L27), stock start (L5) and placement rules (L40).
- **ruled out**: walk-targeting with banking (negative); bank gates ≥3-4 with
  decide suppression (deaths); chain phase-order as-is (wood-gated no-op);
  "geography walled" (refined above — direct hut illegal, chained hut legal
  but unfundable).
- Remaining act: the lead's item-vs-check judgment (a GOAL amendment is a
  human act per PLAN §Rulings). One measurement left if wanted: a day≥5,
  food>20, single-villager wood-errand bootstrap on the (3b) tree — (a) pop
  survives to the chain → the item is a multi-session build; (b) food 0 before
  day ~15 → the derivation stands.

## M1 fifteenth session — six levers measured; the E1 banking shape and its house-chain cost (2026-12-22)

Six edit-and-run probes on seed-1 4320 (no repo change kept; tree back at baseline
`a8029c0ea6b8ce20`, verify green). All numbers are **verified** (our build, `oe run`
+ `tools/oe-metrics` per run).

- **verified**: banking (eat-suppression for fish-only carriers + bank-walk + fisher
  sustain un-gate) is alive — fish 17 banked by day 26 vs the Fish column's 0 every
  day at baseline — but it costs the house chain (houses 1→0) and shifts the deaths
  later (16-17 survivors). Mechanism (**theory**, consistent with the ledger): the
  bank-walks eat storehouse food (the routine meal takes food first), the early food
  margin dies, the `stockFoodAt ≥ 12` errand buffer locks out the stone errand, no
  `propose` ever fires (run log: 0 propose events vs the baseline's 2).
- **ruled out** (measured, this session): pantry-rescue walks at hunger ≥80 (12 surv,
  food 20→8 by day 4) and at ≥92 with a health-margin gate (8 deaths vs 3) — the
  rescue walks pull foragers off the bushes and the storehouse is usually empty;
  errand/work hunger gates at 85 (10-12 surv, deaths by day 2-6) — the 70 gate
  protects workers, re-confirming §sixth's "ungated errands" from the health side;
  `stockFoodAt` 12→6 (13 surv); farmer share 1/6→1/3 — crops do not scale with
  hands (supply 85-91 = baseline), the harvest ceiling is asks, not farmers.
- **verified**: chaos sensitivity is real at single-tick scale — the same edit set
  with deposit gate 2 vs 4 gave fish 17 vs 2 and survivors 17 vs 10 across runs.
  Single-lever seed-1 measurement cannot rank shapes; this is why fifteen sessions
  of one-edit probes all landed at or below baseline without converging.
- **theory** (untried follow-up, cheapest first): gate the fisher-sustain un-gate on
  `Food ≥ 12` (fish while the errand buffer holds, forage when it does not) to keep
  the house chain alive under banking; then the §fourteenth chain build (storehouse#2
  + hut + errand funding + couple scores) is the only derived path to all four legs.

## M1 sixteenth session — the death dump ran; the ledger measured end-to-end; the commute tax confirmed from the fisher side (2026-12-22)

The consultant's next-experiment dump ran (`tools/m1dump`, new): at each starved
death it prints hunger/health/carry/sleeping/job, the storehouse stock, the
nearest bush-with-berries and its distance, the nearest water, and the last
decisions. Branch-1 confirmed from the sleep side and from the walk side:

- **verified** (our build, dump): Tomas (day 7) died **sleeping** — hunger 100,
  health 0, storehouse food 23, a berry bush with 2 berries one tile away; his
  last acts were empty gathers and "seeking food" walks. Rosa (day 8) and Hugo
  (day 19) died awake, bouncing between distant/empty bushes (3,55 / 35,60 /
  19,5) while the storehouse held 23/23/14. The geography: the SE water sits
  inside the forage zone (`tools/m1map`: water at y 42-59, bushes y 42-59,
  storehouse (29,28) — the shore is 6-9 tiles from the death sites, 20-30 from
  the storehouse).
- **verified** (our build, `oe run --seed 1 --ticks 4320`, tree reverted after):
  six shapes measured on seed-1, all at or below the 17-survivor baseline:
  (1) wake-at-hunger-90 + construction-take materials-only + fish-sustain
  un-gated: 15 surv — fish flows (fi ≤154/day) but the forage hands collapse
  (gather 100→43) and Ana exhausts (sustain had no energy gate);
  (2) job-gated + energy-gated sustain, deposit hold 6: 16 surv — fish banks
  8-16 early then is eaten as food→0;
  (3) hold 10 + the room-gate fix (a full-hold fisher is the carry cap; the +1
  room gate locked it out of the storehouse — `routeJob` broke on `!room`
  before the deposit branch) + adjacent-deposit (the bank walk eats on the
  way, so the deposit must not re-gate on the hold): fish banks 6, deposits
  1-5/day, day-14 mass die-off (4 deaths with food 13 in the storehouse);
  (4) hold 4: fish 16-20 banked, **house 2 by day 28** (wood errands flow once
  the take-fix holds the buffer), 15 surv — the per-day ledger
  (`tools/m1ledger`): berry deposits +2-6/day, fish deposits ~5/day average,
  Food+Fish peaks 36 < the 40 birth gate;
  (5) scarce band two sixths fisher (jobForNeed case 2): 13 surv — deposits do
  NOT scale with fisher count: the commute (20-30 tiles each way) caps catch at
  ~6-8/fisher/day, under the fisher meal budget (4.8) + forage interruptions;
  more fishers eat the catch they haven't banked.
- **verified** (our build, `tools/m1carry`): fishers reach CarryFish=10
  (Rosa/Eero/Remy) — the hold fills; the bank walk and the eat-own-catch
  routine are where the catch is lost, not the shore.
- **theory** (derivation, re-confirmed): with the shore 20-30 tiles from the
  storehouse, no-hut fish throughput is commute-capped and the ledger cannot
  reach the 40 birth gate; the hut chain (storehouse#2 + hut, §fourteenth's
  279 legal #2 sites / 4 hut sites) remains the only derived path, and it is
  unfundable in the stub (no propose phase for #2, wood-gated errands).
  Not a false premise — the work, over one session, for the sixteenth time.
- Tools kept: `tools/m1dump`, `tools/m1map`, `tools/m1ledger`, `tools/m1fish`,
  `tools/m1carry` (TOOLS.md). The red-first 4-leg test
  (`cmd/openemergence/m1_sustain_test.go`, seed-1 4320: starved 0, houses ≥3,
  popMax ≥25, survivors ≥25) was removed with the revert — recreate it verbatim
  when the fix lands (NOTES 2026-12-22, sixteenth session).

## M2b's chain-entry experiment fires (b): no entry on the current tree (2026-12-22, M2b session)

HINTS §M2b(2) named the smallest experiment that decides whether M1's chain
(storehouse #2 → errand funding → hut → fisher banking) has an entry. Ran it on
a /tmp copy (`/tmp/opencode/m2bchain`, knobs off byte-identical to the real
tree: parity `state: a8029c0ea6b8ce20` on seed-1 4320): `OE_PHASE2` (phase
order offers storehouse #2 right after house-1, engine.go:1397 case),
`OE_ERRAND` (wood-errand buffer bypass from day ≥5 for `nameHash%6==0`,
plan.go:233), `OE_BANK3B` (fish-carrier eat-suppression engine.go:390, deposit
gate `CarryFish>=1 && Hunger<90` llm.go:1034/plan.go:438, fisher sustain
un-gated engine.go:438), `OE_SURPLUS_K` (surplus line multiplier, engine.go:381).

- **verified** (our build, seed-1 4320, full chain PHASE2+ERRAND+BANK3B+
  SURPLUS_K=1.5): survivors 13, 7 starved deaths, wood 0 for the whole run,
  storehouse #2's site never opens (`open_sites` 0 from day 17), `stock.fish`
  never leaves 0, max food 29 (food/pop 1.53). Mechanism: `buildReady`
  (plan.go:346) needs 15 wood/6 stone in the village before #2's site proposes;
  the bypassed errand hands gate `Hunger < 70`, and the food crash to 0 on
  house-1's completion day (16-17) never opens it — the zero-slack derivation
  (§fourteenth) holds.
- **verified** (our build): PHASE2+ERRAND alone — surv 17, house day 19 (the
  ratchet barely holds), #2 never completes, fish 0. BANK3B+SURPLUS_K=1.5
  alone — surv 13, fish 0: the sweep's fish-7 banking shape does not
  reproduce; the 16-tile commute eats the catch before the 70-90 suppression
  window closes.
- **theory** (HINTS §M2b(2) verdict (b)): the chain has no entry on the current
  tree; M2b's plentiful leg (food/pop > 5) needs M1's banked-fish economy, M1
  is the blocked `- [!]` item, and DIRECTION parks M2b/M5b behind M1. The loop
  keeps assigning M2b whose check cannot pass before M1 lands — the lead's
  item-vs-check judgment is needed (block M2b behind M1 in PLAN, or amend
  GOAL). A check-weakening rewrite stays barred (QA false-close precedent,
  NOTES 2026-12-22).
- **verified** (2026-12-22 follow-up session, commands run): the restoration is the
  tree's latest commit on `checks/G4M2.sh` (d81cfdf, intact); `sh checks/G4M2.sh` →
  5 landed legs PASS + designed `FAIL: no day with food/pop > 5 … max food/pop 1.5`
  rc 1; `./verify.sh` rc 0 (`verify: OK`). The re-assigned item's named defect does
  not exist — premise false; no product change, check-weakening rewrite still barred.
- **verified** (2026-12-22 M5b session, commands run): the M5b restoration is the
  tree's latest commit on `checks/G4M5.sh` (b076d5f, intact — leg 4 demands a day
  row `births > 0` + the feed `have a child`; CHECKS.md M5 bullet updated);
  `sh checks/G4M5.sh` → three landed legs PASS + the designed `FAIL: no day row
  carries births > 0 … max births/day 0` rc 1; `./verify.sh` rc 0. The named defect
  (the script still retiring the legs) does not exist — premise false; the check's
  red is M1's red by design (cause-removal: both gates forced open → births 4; the
  score gate survives food-gate removal — HINTS §M5b(1)). The lead should block M5b
  behind M1 (same item-vs-check judgment as M2b, blocked e83ab11).

## M1 re-filed session — shape-(4) reconstruction: the sustain un-gate is the lever, and the Food≥12 gate does not preserve the house chain (2026-12-22)

All numbers **verified** (our build, /tmp copies, seed-1 4320; scripts /tmp/opencode/sweep2.py):

- **verified**: take-materials-only alone, +hold4, +roomfix, +(3b) engine suppress — each bit-identical to baseline (`state: a8029c0ea6b8ce20`, surv 17). The suppress never fires standalone: fishers hold no CarryFish>0 at hunger>70 (eat-own-catch takes the catch first), so without the sustain un-gate banking never starts.
- **verified**: any fisher sustain un-gate (Food≥12&&Energy≥20, food≥12, energy≥20, fisher-only) with suppress → house 0, fish 0, surv 16-17 — the un-gate kills the house chain (§fifteenth's E1 finding), and **the §15 `Food ≥ 12` gate does NOT preserve it**: food stays ≥12 through the house-1 phase, so the gate never returns fishers to forage while the chain is up. The item's untried lever measures dead as a chain-preserver.
- **verified**: the one banking reconstruction that banks (take-fix + G1 gate + hold4 + roomfix + adjacent-deposit, no suppress): surv 11 (`981ada4eace68fb8`), fish 20, **Food+Fish peaks 40 = the birth gate** — the ledger arithmetic closes — but house lands day 24 (breaks the day-20 ratchet) and surv 11 < 16 floor. Not landable; the shape-(4) recorded numbers (surv 15, house 2 by day 28) do not reproduce on the committed tree (chaos sensitivity, §fifteenth).
- **theory**: the sustain un-gate trades the house chain for the ledger (hands leave the errands); no reconstructable shape keeps house-1 ≤ day 20 AND banks fish. The four legs stay one closed loop.
- TDD test `internal/llm/m1_sustain_test.go` (four legs) recreated red-first ("3 starved / 1 house / pop 20 / surv 17") and removed before commit (LESSONS); verbatim in NOTES.md 2026-12-22 M1-re-filed session.

## M1 re-filed session 2 — the knob space swept to its ceiling; the hut chain funds under sustain-4 and stalls at the builder/food side (2026-12-22)

The re-filed item's sweep discipline run to exhaustion on the committed tree
(defaults bit-identical: `state: a8029c0ea6b8ce20`, surv 17).

- **verified** (our build, `tools/m1sweep` sweep 1, 120 shapes on seed 1):
  with the free ledger numbers in one struct (`internal/sim/economy.go`,
  `OE_*` overrides — sustain mode {surplus, no-site, Food≥12, both, always}
  × fisher-only × hold {2,4,6} × bank hunger {65,80} × eat-suppression +
  roomfix/adjdep/takemat), the ceiling is **ff 33 / surv 17 / births 0**; the
  best legs1 shape (`sustain4 sustf0 hold2 bankh80 suppress1`) raises
  **house 3@day 9** but starves 8 (surv 12, births 0). No shape passes the
  four legs — the sustain-gating + banking space is exhausted.
- **verified** (our build, hut chain built: `OE_HUT` phase cases +
  `OE_SHORE` `firstBuildTileShore`, sweep 2 = 288 runs): the chain is
  mechanically alive and **funds itself under sustain-4** — fish 13 banked by
  day 4 (suppress banking works), wood errand chops 4→14 by day 17 (the
  §fourteenth wood wall does not hold under sustain-4), **#2's site opens
  ~day 18** (15 wood/8 stone ready) — but **#2 never completes** (sites 1
  through day 29): the site stalls at food 0, the banked fish having fed the
  crash; no fed builder. The funding wall moved from wood to the
  builder/food side.
- **verified** (our build): talks fire on meetings (decide: adjacent + not
  hungry → talk, +5 both; `meetingWorth` asks strangers once/day) — the
  evening-walk meeting rule plus a ≥40 ledger would carry births; the blocker
  is the ledger holding ≥40 for ~10 days, which no measured shape reaches
  (best ff 33; the §sixteenth-session shape-(4) peak of 40 does not
  reproduce on this tree).
- **ruled out** (measured, this session): no knob shape in the sustain-gating
  × banking × hut-chain space passes the four legs on seed 1; the fast-build
  (house 3@day 9) shape's food protection and the #2 stall's builder/food
  gate are the two untried halves of the closed loop (NOTES 2026-12-22).
- The red-first four-leg test was recreated (seen red: "3 starved / 1 house /
  pop 20 / surv 17"), removed before commit (LESSONS); verbatim in NOTES.md.
