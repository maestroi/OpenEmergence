# DIRECTION — goal 8, "living nature"

**Focus:** M5 — new worlds have `nature` 1, old worlds keep 0 and their hash: `preChangeRuleDefaults`/`laterRules` nature 0 for old documents, default 1, old-world pins get `nature` 0 — proven by `go test ./internal/sim -run '^TestNatureSaves$' -count=1 -v | grep -q '^--- PASS: TestNatureSaves'`; then M6 (`sh checks/G8nature.sh`).
**Parked:** the default of the rule `nature` stays 0 until M5. Long runs and tuning wait for M6. No speed or fix items: every recorded check passes (183) and the flagged scripts re-run nothing (Rulings).
**Watch:** the ladder advances one green item per session (M1–M4 done, each with a negative control); `TestNatureSaves` does not exist yet — red by design; no red check, no failing pattern — do not invent work.

**Rulings:**

- **The plan stands.** Do not split items, do not add `[checks]` or `[devops]` items: every item brings its own quick test, M6 and M8 bring the scripts. Add an item only for a check that fails or a fault a tester saw.
- **Numbers are first guesses.** Every number is a rule. A number is changed only when an outcome of GOAL.md fails with it. Exact balance is a later goal.
- **`nature` 0 means nothing changes**: the same state hash as before this goal.
- **Old tests that break when `nature` becomes 1** (M5) pin an older world: they get `nature` 0 in their rules, as was done for `layout`, `evolve`, `years` and `town`. Never change the product back for them.
- **Release, tag and merge are done by a person.** The release is proven locally.
- **Speed review, no item (2026-12-25).** The loop flagged `checks/donegate.sh`, `checks/G7release.sh` and `checks/G6M10.sh` as re-running other checks; read, they run none — donegate was de-duplicated 2026-12-22 and runs no yardstick, and the other two only grep the pin files for the version string (the claim matched filenames inside pin lists, not invocations). The slowest checks (the 5m page-assertion fix, the 3m version-manifest wire, the 3m M4c yardstick, whose second `G3M4.sh` run is the determinism assertion) each prove their own surface inside the 10m limit. Scripts left alone; no speed item.
- **Same-name State pages do not apply (2026-12-25).** `wiki/State of M3/M5/M6.md` are closed-goal history of goal-4/5/6 milestones with the same labels; goal-8's M3 (winter roots), M5 (saves) and M6 (real runs) are different work and none of their causes is evidenced against by those pages. Read them for the record; they change no item.
- **Speed flags re-confirmed, no item (2026-12-25, second pass).** The loop re-flagged the same three scripts; re-read: `donegate.sh` runs only `test -f` and `sh -n` on the yardsticks (never executes them), G7release/G6M10 only list pin filenames in a grep loop. Ruling stands; no speed item.