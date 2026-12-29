# Direction

**Focus:** One thing next: a pupil must not sleep through the morning. Create `checks/school-pupil-asleep.sh` and fix the cause, proved by `go build -o /tmp/opencode/oe ./cmd/openemergence && BIN=/tmp/opencode/oe sh checks/school-pupil-asleep.sh`, then the `[ux]` re-check; M7 waits.
**Parked:** M7 and everything after it until the pupil-asleep fix and re-check close — the hunger queue is closed, but the pupil-asleep fault was seen live at day 180 10:00 and its check does not exist yet. The seed-7 hunger fault in LATER.md stays set aside.
**Watch:** Hunger work timed out twice when bundled and a NOTES claim that `checks/school-pupil-asleep.sh` had been run is false — the file is absent from the tree, so create it fresh; `checks/discoveries-page.sh` re-verified green 2026-12-29 (rc 0), its recorded failure is stale.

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
