# Direction

**Focus:** M4c first — correct the CHANGELOG “The school at work” names (Uana → the M4a teacher/pupil, Mmoro/Dkezi) and remove the overnight claim, and rewrite the `school-tryit-day180` CHECKS.md bullet to describe the check without naming villagers, proved by `sh checks/school-tryit-day180.sh && ! grep -q 'Uana' CHANGELOG.md && ! grep -qi 'stays at the school overnight' CHANGELOG.md && grep -q 'school-tryit-day180' CHECKS.md`; then M5, the child's panel progress.
**Parked:** releases, tags and version bumps; more than one school or teacher; food carried to school; schools for old saves; any new balance of food or jobs.
**Watch:** M2 and M3 change every name, day and hash of a world with `school` 1, so record examples only after them; never loosen a limit of `TestSchoolOutcomes12`; with `school` 0 the hashes must stay; `-run` with no matching test exits 0, so grep `--- PASS`; M3 landed at `SchoolReach` 20, not 16; the recorded `discoveries-page` red is handled by M7's discovery-count corrections, not a separate fix; M5 `days` is the larger of `schoolMornings` and `writeDays / school_morning_days`, not their sum, because `writeDays` already grows by 3 per morning.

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
