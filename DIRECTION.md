# Direction

**Focus:** One thing next: create `checks/school-page.sh` (World A only, the prerequisite above), proved by `sh checks/school-page.sh`, then `checks/school-fresh-day200.sh` proved by `go build -o /tmp/opencode/oe ./cmd/openemergence && BIN=/tmp/opencode/oe sh checks/school-fresh-day200.sh`, then the `[ux]` re-check; M7 waits. The pupil-asleep and hunger fixes are closed — do not re-open them.
**Parked:** M7 and everything after it until the two prerequisites and the `[ux]` re-check close. Also parked: a fix for `checks/G3M6.sh` (M6 auto day-length) — re-ran failing 2026-12-30 (`FAIL: slow fake auto: day did not lengthen or model share < 45`), a second consecutive failure, but no fix item while the `[ux]` re-check is unchecked; file exactly one next review, above M7, once the re-check closes. The seed-7 hunger fault in LATER.md stays set aside.
**Watch:** The `[ux]` re-check was reopened twice by QA because it stood on unscripted play; the split into the two prerequisite checks above is the fix for that pattern — the re-check now stands on scripted legs, not on another narrative. G3M6's slow-fake share sits at the documented 45% flake band (wiki/Auto pace: re-run clean before attacking code), but two consecutive failures now mean the next review files one fix item rather than another bare re-run.

**Rulings:**
- The part built by the quick sessions stays. Only what the items name is redone.
- The teacher sleeps at home like everybody else; sleeping at the school is ruled out, also when mornings get tight. M3 lists what may be tried instead, in order.
- Who would pass hunger 90 before noon eats before going to school. This is worked out from hunger and time, it is not a new rule in the admin panel.
- "4 of 10 days" counts home days too, three for one morning. A child that has been at school shows the school line, never both lines.
- A pupil is an older child with at least one morning, or some minutes today, at a standing school. The teacher keeps the pupils' names in its panel until the next morning's choice.
- The discovery counts only where the rule can work: old saves and worlds with `care` 0 stay at 10, new worlds have 11. Older checks change only that number.
- Examples in TRY-IT are read by their check from the guide itself; no check has a villager's name written into it.
- An item's check tests what the item adds. `./verify.sh` and the older checks run at the end; `internal/sim` alone takes over 8 minutes, so no item's check runs that whole package.
- GOAL.md asks for no release, so M9 is a docs item and there is no release prep. The branch ends ready for a pull request.
- The recorded `discoveries-page` failure was stale: re-run 2026-12-29 (lead review) `sh checks/discoveries-page.sh` passes rc 0 with the current tree, confirmed again on re-run the same day. No separate fix; M7 still corrects its `of 10` counts when it adds the school discovery, and that change must be re-verified then.
