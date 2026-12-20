# Careless model starvation (goal-3 M5 / GOAL outcome 6)

GOAL outcome 6: a fake that never answers `eat` (always `gather`/`move_to` with
an empty target) must not starve the village — 10/10 alive after 3 game days
(`sh checks/G3M5.sh` gates tick ≥ 440, all health > 0, `deaths[]` empty).

- **verified (GOAL.md — the game's own rules):** hunger +1/tick cap 100, start
  hunger 20 / carry 3, eating −30, routine eat needs hunger > 70 **and food
  carried**, health −1/tick above hunger 90, death at 0. Bushes: 20 × 5
  berries, +1 berry per bush per 36 ticks (regrowth 0.55 berries/tick vs a
  village's ~0.33 — enough if the food can be reached).
- **verified (our build, live measurement 2026-12-20, seed 1, the G3M5 fake):**
  with the engine refusing every empty-target action the village starves —
  routine eating fires 3× on the starting carry, first deaths tick 259–269,
  all dead far before tick 440. Food never arrives because no action is
  actionable: `gather` needs an adjacent bush, `move_to ""` is refused.
- **ruled out (earlier attempt's conclusion, overturned 2026-12-20):** "no
  GOAL-conforming product can reach tick 440" — false. GOAL outcome 6 demands
  the village survive exactly this fake, so the engine must fulfil the
  model's careless intent instead of refusing it: a model `gather` with an
  empty target walks the villager to the nearest tile beside a bush holding
  berries (`nearestGatherTileFor`, claimed-tile spread), and the walk and the
  pick are **one decision** — `gatherIntent` completes the gather on arrival
  (a walk ending beside the bush picks; saved with the villager). The stub
  keeps goal-2's refusal — its empty-bush probe is outcome 4's comparison.
  With it: G3M5.sh ×3 PASS, 10/10 alive at tick ≥ 440.
- **verified (our build):** the walk-only version (walk, no arrival pick) was
  flaky — meeting asks and the 06:00 plan ask clear an in-flight walk
  (`execute` nils the path on any non-move decision), and walkers stranded at
  hunger 100 / carry 0 (`FAIL: villagers starved` on one run, PASS on the
  next). The arrival pick removes the stranded cycle; 3/3 PASS after.
- **verified (our build, deaths surface):** deaths are recorded in the world
  (`Death{Name,Tick,Cause}`, cause `starved` above hunger 90 else
  `exhausted`), never trimmed, exposed as `/api/state` `deaths[]` (always an
  array, empty while nobody died), rendered in the feed as `Name died:
  starved` and listed in the panel (`#deaths`).
- **theory (why the fake is empty-target):** outcome 6 mirrors the
  2026-12-19 measurement (villagers carried 2–7 berries; the model simply
  never said `eat`). The empty-target fake is stricter — it issues no
  actionable action — so survival requires the engine-side fulfilment above,
  which is what outcome 6's "routine eating does not depend on the model"
  needs to hold.

Status: M5 check green (2026-12-20): `sh checks/G3M5.sh` PASS ×3; unit gates
`TestCarelessModelGatherEmptyTargetWalksToBush`,
`TestCarelessGatherCompletesOnArrival`, `TestStubGatherEmptyTargetStillRefused`,
`TestDeathsListedInStateAndFeed` (CHECKS.md bullet; ci.yml runs the literal
names for outcome 6).
