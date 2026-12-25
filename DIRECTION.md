# DIRECTION — goal 7, "a village becomes a town"

**Focus:** M6 — real villages get there: write `checks/G7town.sh` (build, play seeds 512/612/621/650 @17280, seeds 1-5 @28800, seeds 1-5 town-0 @17280 in parallel with `--metrics`, add stage + daily stone to the metrics), prove GOAL outcomes 1, 2 and 6 from those files; check `sh checks/G7town.sh`. M1-M5 are closed and green; the program runs end to end.
**Parked:** M7 page work stays below M6 — M6's tuning may change rule values the page shows, and the ladder order holds. No speed item: donegate.sh and G6M10.sh re-read this run — neither re-runs any yardstick (donegate only `test -f`/`sh -n` + ci.yml greps; G6M10 only greps pin files, builds and greps README); the loop's re-run note is stale again.
**Watch:** the loop's recorded reds are stale again — M1/M3/T1 were recorded before the M5 commit (15:33); M1/M3 re-measured green on this tree (15:36), T1's golden needed the town-0 pin. Re-measure once before planning, never re-plan from the record.

**Rulings:**

- **The plan stands.** Do not split items, do not add `[checks]` or `[devops]` items: every item brings its own quick test, M6 and M8 bring the scripts. Add an item only for a check that fails or a fault a tester saw.
- **Numbers are first guesses.** Every number of the pit, the workshop and the tools is a rule. A number is changed only when an outcome of GOAL.md fails with it. Exact balance is a later goal.
- **`town` 0 means nothing changes**: the same state hash as before this goal. Everything new asks `w.townOn()` first, the hash and the list of jobs too.
- **Old tests that break when `town` becomes 1** (M5) pin an older world: they get `town` 0 in their rules, as was done for `layout`, `evolve` and `years`. Never change the product back for them.
- **Release, tag and merge are done by a person.** The release is proven locally.
- **No speed item (re-confirmed 2026-12-25 15:35).** Both scripts read again: donegate.sh re-runs no yardstick (only `test -f` + `sh -n`, pinned by donedup_test.go) and G6M10.sh only greps pin files, builds and greps the README; the loop's re-run note is stale.
- **The wiki State of M1/M3/M5/M6 pages are history for goal 7.** They sum up attempts on the pre-jobs-engine economy (hand economy, birth gates); goal 7's M1-M9 have no attempts yet and those causes do not explain goal 7's stone/town outcomes. (State of M6 re-read 2026-12-25: goal-5's M6, closed green — same verdict.)
- **The water-census reds are closed.** The page's water draw was intact; the pin was path sand (measured 2026-12-25). The census points at the drawn bank's night blend (32,84,122) with the strict shape kept (>1000 px ±3, never a colour count); `sh checks/M1.sh && sh checks/M3.sh` green on this tree (re-measured once this run, after M5).
- **Recorded reds are re-measured before planning.** All four loop-recorded failures were re-measured and pass on this tree as of 2026-12-25 (M1/M3 green after M5; T1 fixed by its re-pin below); the plan-T1 retirement holds while T1 load-test knobs passes. No fix items added this run.
- **T1's golden is an old-world pin (2026-12-25, lead).** M5's town-1 default moved the default-world count to 33 (deaths 0, births 8, all 25 fed — meaning kept, golden moved); the check now pins `town` 0 via `--rules` per the ruling above and reproduces the recorded `survivors: 34` / `state: 8299ebd2f1e0b27e` exactly (measured, full command green once). The product was not changed for it.
