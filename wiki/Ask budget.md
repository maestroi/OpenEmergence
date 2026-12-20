# Ask budget (goal 3 M1b-2)

GOAL.md "When the model is asked" and "Routine" are the reference: the ask
rules gate every ask, so a stub seed-1 run averages at most 80 asks per game
day while plans and routines still drive most daytime actions.

## Facts

- **our build: verified** (`internal/sim/engine.go` M1b-2): a day plan at
  06:00 or when a villager wakes after 06:00 (a daytime nap ends when energy
  recovers at `EnergyWakeAt = 30`, `TestAskRulesWake` red first then green);
  a decision on a failed step, a finished plan (clears the plan), a meeting
  (friend/rival/unmet today — `metToday` resets at the day's end), hunger
  above 90 or health below 30 with no food carried; `askReady` enforces the
  6-tick spacing (`lastAsk`); a need does not interrupt a walk (`len(path) >
  0` skipped — it stopped the 6-tick seek thrash that starved the village).
- **shared bushes starve two** (our build: measured): `adjacentBushFor` /
  `gatherableFor` / `nearestGatherTileFor` and `nearestFieldTileFor` keep
  villagers from all walking to the same bush/field tile; `TestAskRulesOwnBush`
  pins it. Stub `decide()` talks on a meeting before field work so friends
  form and `give` happens (goal-2 M4 still green).
- **live brain asks once per trigger; replay drains recorded decisions**
  (`brainIsRecorded`): a non-recorded brain's non-instant decision ends the
  ask (M5's `TestThinkingPanelWhileWaiting` hung while chaining), while a
  replay consumes its recorded decisions in order (`M6.sh` green).
- **measured on seed 1 @1440**: `asks.total 554`, `per_day 55.4`,
  `classes {plan_step 612, routine 599, decision 320, fallback 0}`; seed 1
  @10000 survivors 10. `sh checks/G3M1.sh` → PASS (all checks).
