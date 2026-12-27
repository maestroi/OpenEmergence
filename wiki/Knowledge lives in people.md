# Knowledge lives in people

goal-9 M12. Knowledge is not in the well or the site, it is in the people:
a builder learns by working beside one who knows, a child at midnight, and
when the last who knows dies the village loses the idea until a fire brings
it back ([[Somebody thinks of it]]).

- `wellBuildTick(i, si)` in `well.go`, hooked in the `build` case of
  `execute` (`internal/sim/engine.go`) after the work is added and before
  the well can be finished: the builder's `WellBuilt` is set to `w.tick`,
  and a builder who does not know learns from an adult knower within 1
  square of the site (Manhattan to the 2x2 footprint) whose `WellBuilt` is
  in `[tick-6, tick]` and > 0; line
  `<name> learned how to build a well from <other>.`. **verified** (our
  build: TestWellKnowledge; negative control with the hook removed fails
  the learn and line legs).
- `Villager.WellBuilt int` saved as `wellBuilt,omitempty` (both sides of
  `save.go`) and hashed in `hashFire`'s villager loop (so it rides the
  hash only once a fire has ever started, GOAL "Conventions").
  **verified** (our build: save/replay legs of TestWellKnowledge;
  TestFireOffIsTheOldGame pin unchanged).
- `childKnowledge()` in `endTick`'s midnight block: a living child with a
  living parent who knows (`shift.Parents`, index+1) learns, without a
  line. **verified** (our build: TestWellKnowledge child leg; control with
  the call removed fails "the child did not learn from its parent").
- `lastWellKnower(i)` called beside `w.lost(i)` in the death block, for
  any cause and independent of `people`: when the dead one held "well" and
  nobody living knows any more, `<name> was the last who knew how to build
  a well.` **verified** (our build: TestWellKnowledge kill leg, line
  counted once).
- From then on `allowed("well")` is false (M11's rule, unchanged): no new
  well is begun, a begun one may be finished, standing ones keep working
  (water drawn, fields grow). A later fire brings the idea back through
  `ideas()` ([[Somebody thinks of it]]). **verified** (our build:
  TestWellKnowledge, with `idea_chance` 1000, both with people 20 and 0).
- `DayStat.Knowers` filled in `daySnapshot` (living knowers), out of the
  hash like `Wells`. **verified** (our build: TestWellKnowledge rows 1
  then 0).

Traps found (our build): `Health = 0` alone is healed (+1) before the
death block reads it — kill a prepared villager by hunger 200 with health
1; `w.burned` is cleared at the top of `Tick`, so it cannot be set from
outside; a fresh world's `w.tick` is 0, which collides with "never built"
(`WellBuilt 0` guard) — the test starts at tick 1; a village of 39-40 with
`well_people` 20 wants only `max(1, 39/20) = 1` well, so the "one wanted"
legs need `well_people` 10; and during the prepared phase the site's
builders legitimately learn from the knower (M12 working), so the kill leg
resets the other knowers as setup.