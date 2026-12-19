# Headless run

M2a: `openemergence run --seed N --ticks T` steps the world headlessly and prints
`seed N`, feed lines `Name: action (reason)`, `survivors: N`, `state: <hex>`
(GOAL.md L12, PLAN contract). Exit 0.

## Engine facts (GOAL.md is the reference; no external spec exists)

- **Events, not ticks** drive the Brain (GOAL.md L27): action ends/fails, hunger
  passes 70, energy drops below 20, a new adjacency, and 06:00 (tick%144==36) /
  22:00 (tick%144==132). At most 3 asks per villager per tick bounds instant
  eat/gather chains. **verified** (GOAL.md; our build: `TestHungerPassing70AsksBrainOnce`
  sees 10 asks at tick 36 + 10 at tick 50 after 50 ticks).
- **Needs** (GOAL.md L24): hunger +1/tick to 100; energy -1 awake / +3 asleep;
  health -1 above hunger 90 or below energy 10, else +1 to 100; 0 health = death,
  grave on the map. **verified** (GOAL.md text; M2b's `Needs*` tests will pin it).
- **Berry economy** (GOAL.md L25): 20 bushes x 5 berries, regrow 1/36 ticks
  (0.55 berries/tick map-wide); eat -30 hunger; carry cap 10. Demand with the stub
  is ~1 berry/30 ticks/villager = 0.33/tick for 10 villagers, so it is sustainable
  in theory, and our build confirms it: seed 1 survives 600 ticks (and 10000) with
  all 10 villagers alive. **verified** (our build: `run --seed 1 --ticks 600` →
  `survivors: 10`; the 0.33/tick figure is theory from GOAL.md numbers).
- **Movement**: BFS paths over grass (trees/water block); bush tiles are standable
  but gathering needs an orthogonally adjacent bush, so the stub walks to the
  nearest tile adjacent to a bush with berries (`NearestBushX/Y` in the view).
  **verified** (our build: `TestM2AVillagersWalkAvoidingWaterAndTrees`).
- **Stub** (GOAL.md L30): eat if hungry+carrying; else gather if adjacent bush;
  else walk to a berry bush; else sleep if night/energy<20; else talk if a
  villager is adjacent; else seeded-rng pick (stroll/idle). Short reasons.
  **verified** (our build: `TestStubIsDeterministicFromSeed`, seed-1 600-tick run).
- **State hash**: FNV-64a over seed, tick, per-villager id/pos/needs/carry/dead/
  action, per-bush pos/berries (GOAL.md L32). Field joins it at M2c.
  **verified** (our build: same seed twice -> identical `state:` line).

## M2 metrics (GOAL L16)

- `run --metrics FILE` writes `{days:[{day, population, food, actions{eight
  keys}}]}`. One row per game day: completed days freeze at the day boundary
  (tick%144==0) with end-of-day population and food; the current partial day
  comes from live counters. `food` = berries on the 20 bushes summed; every
  one of the eight action keys is always present (zero included); counts match
  the feed lines one-for-one. **verified** (our build:
  `go test ./cmd/openemergence -run TestRunMetrics` — 300 ticks → 3 rows,
  day 0 = pop 10, food 99, eat 33/sleep 23/idle 26/move_to 17/talk 12/
  gather 3, sums == feed lines; same seed twice → identical metrics and
  state hash; `sh checks/M2.sh` → PASS on 10000 ticks).

## Dead ends

- The first build hung every test: `w.bushAt[j] >= 0` on a missing map key reads
  the zero value 0, which satisfies `>= 0`, so the villager-start loop never
  terminated. Fixed with an `isBush` existence check. Go map zero-value trap —
  check membership with `_, ok`, never by comparing the zero value.
- Three more mechanical fixes before tests ran: composite literal in a `for`
  init statement, a missing `hash` import, gofmt alignment.

Related: [[Walking skeleton]], [[Checks yardstick]].

