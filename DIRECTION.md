# DIRECTION — goal 7, "a village becomes a town"

**Focus:** M2 — a stone village becomes a town: the third `stages` entry, the `workshop` spec, the last-stage helper and `wished()` gating, proved by `go test ./internal/sim -run '^TestTownStage$' -count=1 -v 2>&1 | grep -q '^--- PASS: TestTownStage'`. M1 (quarry pit) and the water-census fix are closed and green.
**Parked:** the `town` default stays 0 until M5. Long runs and tuning wait for M6. No speed item: donegate.sh only does `test -f`/`sh -n` on M1–M8 and G6M10.sh only greps pin files (re-verified 2026-12-25) — the loop's re-run note predates the 2026-12-22 dedup. The 12:40 CI-failed log is the abandoned from-stone attempt, not this branch.
**Watch:** recorded reds go stale: all four loop-recorded failures were already fixed on the tree before the record updated (census re-point 22f2282, T1 re-record 145525e) — re-measure once, never re-plan from them. Human release merges move pinned counts (T1 32→34); re-record with both sides measured (LESSONS: old baselines are dead).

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