# DIRECTION — goal 7, "a village becomes a town"

**Focus:** M4 — tools make work faster and wear out: `Villager.tool`, the `effort(i)` helper in `chop`/`quarry`/`build`, the farmer's same-tick replant, wear at `tool_uses`, proved by `go test ./internal/sim -run '^TestTownTools$' -count=1 -v 2>&1 | grep -q '^--- PASS: TestTownTools'`. M1–M3 (quarry pit, town stage, toolmaker) are closed and green.
**Parked:** `town` default stays 0 until M5. M6 long runs and tuning wait for M4/M5. No speed item: donegate.sh and G6M10.sh read directly this run — neither re-runs any yardstick (donegate only `test -f`/`sh -n` + ci.yml greps; G6M10 only greps pin files and builds); the loop's re-run note is stale.
**Watch:** recorded reds go stale — all four loop-recorded failures were superseded by same-day green runs before the record updated; re-measure once, never re-plan from them. The ladder is green today (water fix, M1, M2, M3); no repeated-failure pattern to attack.

**Rulings:**

- **The plan stands.** Do not split items, do not add `[checks]` or `[devops]` items: every item brings its own quick test, M6 and M8 bring the scripts. Add an item only for a check that fails or a fault a tester saw.
- **Numbers are first guesses.** Every number of the pit, the workshop and the tools is a rule. A number is changed only when an outcome of GOAL.md fails with it. Exact balance is a later goal.
- **`town` 0 means nothing changes**: the same state hash as before this goal. Everything new asks `w.townOn()` first, the hash and the list of jobs too.
- **Old tests that break when `town` becomes 1** (M5) pin an older world: they get `town` 0 in their rules, as was done for `layout`, `evolve` and `years`. Never change the product back for them.
- **Release, tag and merge are done by a person.** The release is proven locally.
- **No speed item this run.** donegate.sh re-runs no yardstick (only `test -f` + `sh -n`, pinned by donedup_test.go) and G6M10.sh only greps pin files; the loop's re-run note is stale.
- **The wiki State of M1/M3/M5/M6 pages are history for goal 7.** They sum up attempts on the pre-jobs-engine economy (hand economy, birth gates); goal 7's M1–M9 have no attempts yet and those causes do not explain goal 7's stone/town outcomes.
- **The water-census reds are closed.** The page's water draw was intact; the pin was path sand (measured 2026-12-25). The census points at the drawn bank's night blend (32,84,122) with the strict shape kept (>1000 px ±3, never a colour count); `sh checks/M1.sh && sh checks/M3.sh` green on this tree (re-measured once this run).
- **Recorded reds are re-measured before planning.** All four loop-recorded failures (M1/M3 yardsticks, T1 load-test knobs, retired plan-T1) pass on this tree as of 2026-12-25, each run once; the plan-T1 retirement holds while T1 load-test knobs passes (it does). No fix items added this run.
- **The CI-failed log is not this branch's.** The 12:40 log (TestChoicesMatter at the ¾ boundary, years-off hash) is the abandoned from-stone goal-7 attempt pre-0.8.0 pins; the current branch's `./verify.sh` is green (`verify: OK`, re-run once) — no plan item from it.
