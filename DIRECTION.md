# DIRECTION — goal 8, "living nature"

**Focus:** M1, then down PLAN.md in order. The plan was written for this goal by a stronger model that read the code; its design choices are made. Build them, don't reopen them.
**Parked:** the default of the rule `nature` stays 0 until M5. Long runs and tuning wait for M6.
**Watch:** the edges named in each item. In the goal before this one the small faults that got through were all edges: a rule switched off, a hash that missed a field, a text that promised more than the program does.

**Rulings:**

- **The plan stands.** Do not split items, do not add `[checks]` or `[devops]` items: every item brings its own quick test, M6 and M8 bring the scripts. Add an item only for a check that fails or a fault a tester saw.
- **Numbers are first guesses.** Every number is a rule. A number is changed only when an outcome of GOAL.md fails with it. Exact balance is a later goal.
- **`nature` 0 means nothing changes**: the same state hash as before this goal.
- **Old tests that break when `nature` becomes 1** (M5) pin an older world: they get `nature` 0 in their rules, as was done for `layout`, `evolve`, `years` and `town`. Never change the product back for them.
- **Release, tag and merge are done by a person.** The release is proven locally.
