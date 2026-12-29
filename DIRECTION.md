# Direction

**Focus:** M1a first — the non-sim suites green without touching `verify.sh`, proved by `GOFLAGS=-timeout=30m go test -count=1 ./cmd/openemergence ./internal/llm ./tools/...`; then M2 breakfast, M3 teacher's sleep, then M4 re-derives TRY-IT from the real world (its current `Uana is not teaching at 10:00` failure is expected until M2/M3 land, and is M4's job, not a separate fix).
**Parked:** releases, tags and version bumps; more than one school or teacher; food carried to school; schools for old saves; any new balance of food or jobs.
**Watch:** M2 and M3 change every name, day and hash of a world with `school` 1, so record examples only after them; never loosen a limit of `TestSchoolOutcomes12`; with `school` 0 the hashes must stay; `-run` with no matching test exits 0, so grep `--- PASS`.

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

- [architect] The lead's first change to the plan was put back: M5's new formula for `days` counts school mornings twice. `writeDays` already grows by `school_morning_days` (3) for each morning at school (`internal/sim/school.go:354`), so `schoolMornings + writeDays/3` shows 8 of 10 after 4 mornings, and 15 home days plus 2 mornings give 2 + 21/3 = 9, not the 
