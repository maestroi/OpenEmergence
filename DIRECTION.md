# DIRECTION — goal 8, "living nature"

**Focus:** M1 — a stump near a standing tree grows back under `natureOn()`, a lonely one stays — proven by `go test ./internal/sim -run '^TestNatureForest$' -count=1 -v | grep -q '^--- PASS: TestNatureForest'`; then down the ladder in order.
**Parked:** the default of the rule `nature` stays 0 until M5. Long runs and tuning wait for M6.
**Watch:** the ladder is new — the State-of pages are closed-goal history, no item rests on a cause they evidence against. The loop's "scripts re-run checks" flags were filename matches, not invocations (Rulings); re-measure a loop claim before planning around it.

**Rulings:**

- **The plan stands.** Do not split items, do not add `[checks]` or `[devops]` items: every item brings its own quick test, M6 and M8 bring the scripts. Add an item only for a check that fails or a fault a tester saw.
- **Numbers are first guesses.** Every number is a rule. A number is changed only when an outcome of GOAL.md fails with it. Exact balance is a later goal.
- **`nature` 0 means nothing changes**: the same state hash as before this goal.
- **Old tests that break when `nature` becomes 1** (M5) pin an older world: they get `nature` 0 in their rules, as was done for `layout`, `evolve`, `years` and `town`. Never change the product back for them.
- **Release, tag and merge are done by a person.** The release is proven locally.
- **Speed review, no item (2026-12-25).** The loop flagged `checks/donegate.sh`, `checks/G7release.sh` and `checks/G6M10.sh` as re-running other checks; read, they run none — donegate was de-duplicated 2026-12-22 and runs no yardstick, and the other two only grep the pin files for the version string (the claim matched filenames inside pin lists, not invocations). The slowest checks (the 5m page-assertion fix, the 3m version-manifest wire, the 3m M4c yardstick, whose second `G3M4.sh` run is the determinism assertion) each prove their own surface inside the 10m limit. Scripts left alone; no speed item.
