# DIRECTION — goal 7, "a village becomes a town"

**Focus:** M1, then down PLAN.md in order. The plan was written for this goal by a stronger model that read the code; its design choices are made. Build them, don't reopen them.
**Parked:** the default of the rule `town` stays 0 until M5. Long runs and tuning wait for M6.
**Watch:** time spent on proof instead of the game. The goal before this one was cut down for that.

**Rulings:**

- **The plan stands.** Do not split items, do not add `[checks]` or `[devops]` items: every item brings its own quick test, M6 and M8 bring the scripts. Add an item only for a check that fails or a fault a tester saw.
- **Numbers are first guesses.** Every number of the pit, the workshop and the tools is a rule. A number is changed only when an outcome of GOAL.md fails with it. Exact balance is a later goal.
- **`town` 0 means nothing changes**: the same state hash as before this goal. Everything new asks `w.townOn()` first, the hash and the list of jobs too.
- **Old tests that break when `town` becomes 1** (M5) pin an older world: they get `town` 0 in their rules, as was done for `layout`, `evolve` and `years`. Never change the product back for them.
- **Release, tag and merge are done by a person.** The release is proven locally.
