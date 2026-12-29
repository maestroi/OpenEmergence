# Direction

**Focus:** M6 first — the teacher's panel names its pupils (`Teaches · Ana, Lio`, `teachers 1 of 1`, afternoon helping line), proved by `sh checks/school-teacher-panel.sh`; then the first-real-play `[ux]` item, then M7, the school discovery.
**Parked:** releases, tags and version bumps; more than one school or teacher; food carried to school; schools for old saves; any new balance of food or jobs.
**Watch:** M2 and M3 change every name, day and hash of a world with `school` 1, so record examples only after them; never loosen a limit of `TestSchoolOutcomes12`; with `school` 0 the hashes must stay; `-run` with no matching test exits 0, so grep `--- PASS`; M3 landed at `SchoolReach` 20, not 16; M5 `days` is the larger of `schoolMornings` and `writeDays / school_morning_days`, not their sum, because `writeDays` already grows by 3 per morning; the recorded `discoveries-page` red is stale — re-run 2026-12-29 it passes (rc 0), and M7 alone corrects its counts when it adds the school discovery.

**Rulings:**
- The plan's items are to be built as they stand and not reopened, split or reordered without a failing check.
- The part built by the quick sessions stays. Only what the items name is redone.
- The teacher sleeps at home like everybody else; sleeping at the school is ruled out, also when mornings get tight. M3 lists what may be tried instead, in order.
- Who would pass hunger 90 before noon eats before going to school. This is worked out from hunger and time, it is not a new rule in the admin panel.
- "4 of 10 days" counts home days too, three for one morning. A child that has been at school shows the school line, never both lines.
- A pupil is an older child with at least one morning, or some minutes today, at a standing school. The teacher keeps the pupils' names in its panel until the next morning's choice.
- The discovery counts only where the rule can work: old saves and worlds with `care` 0 stay at 10, new worlds have 11. Older checks change only that number.
- Examples in TRY-IT are read by their check from the guide itself; no check has a villager's name written into it.
- An item's check tests what the item adds. `./verify.sh` and the older checks run at the end; `internal/sim` alone takes over 8 minutes, so no item's check runs that whole package.
- GOAL.md asks for no release, so M9 is a docs item and there is no release prep. The branch ends ready for a pull request.
- The recorded `discoveries-page` failure (day-100 leg, 14h47m old at the 2026-12-29 lead review) was stale: re-run once, `sh checks/discoveries-page.sh` passes rc 0 with the current tree. No separate fix; M7 still corrects its `of 10` counts when it adds the school discovery, and that change must be re-verified then.
