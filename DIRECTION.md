# DIRECTION — goal 7, "a village becomes a town"

**Focus:** the water-census fix at the top of the ladder: the served page must draw the water the world has — prove with `sh checks/M1.sh && sh checks/M3.sh` (both exit 1 today at `water bank pixels 0`). Then down the ladder in order: M1 quarry pit, M2 town, M3 toolmaker, …
**Parked:** the `town` default stays 0 until M5. Long runs and tuning wait for M6. No speed item: donegate.sh only does `test -f`/`sh -n` on M1–M8 and G6M10.sh only greps pin files — the loop's re-run note predates the 2026-12-22 dedup.
**Watch:** DONE-gate reds keep arriving from later goals moving earlier goals' pinned surfaces; this one is a product regression, not a stale pin (atlas unchanged, water missing from the draw) — fix the page, keep the census strict. The wiki State-of-M1/M3/M5/M6 pages sum up the pre-jobs-engine economy: history for goal 7, do not plan from their causes.

**Rulings:**

- **The plan stands.** Do not split items, do not add `[checks]` or `[devops]` items: every item brings its own quick test, M6 and M8 bring the scripts. Add an item only for a check that fails or a fault a tester saw.
- **Numbers are first guesses.** Every number of the pit, the workshop and the tools is a rule. A number is changed only when an outcome of GOAL.md fails with it. Exact balance is a later goal.
- **`town` 0 means nothing changes**: the same state hash as before this goal. Everything new asks `w.townOn()` first, the hash and the list of jobs too.
- **Old tests that break when `town` becomes 1** (M5) pin an older world: they get `town` 0 in their rules, as was done for `layout`, `evolve` and `years`. Never change the product back for them.
- **Release, tag and merge are done by a person.** The release is proven locally.
- **The goal-2 reds are a product regression.** Measured on this tree (2026-12-25): the state carries 195 water tiles (x 0-63, y 1-56), the census counts 0 bank pixels, the atlas sheets are unchanged — fix the page's water draw; the old `[x]` green claims of M1/M3 are re-proven by the fix item, not trusted.
- **No speed item this run.** donegate.sh re-runs no yardstick (only `test -f` + `sh -n`, pinned by donedup_test.go) and G6M10.sh only greps pin files; the loop's re-run note is stale.
- **The wiki State of M1/M3/M5/M6 pages are history for goal 7.** They sum up attempts on the pre-jobs-engine economy (hand economy, birth gates); goal 7's M1–M9 have no attempts yet and those causes do not explain goal 7's stone/town outcomes.