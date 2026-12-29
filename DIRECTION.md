# Direction

**Focus:** The hunger queue first, in PLAN order: rework the routine hunger-before-90 gate so `checks/school-hunger.sh` is live (`.village.food_days`, non-vacuous), then breakfast participants, then no-one-above-90 on seed 7 too, then a pupil asleep at school; proved by `go build -o /tmp/opencode/oe ./cmd/openemergence && BIN=/tmp/opencode/oe sh checks/school-hunger.sh`.
**Parked:** M7 (school discovery) and everything after it until the four hunger fixes and the re-check close — the hunger faults were reproduced live and twice timed out when bundled, so they queue ahead of the discovery.
**Watch:** Hunger work timed out twice when one item tried to fix gate, check and outcomes together — keep the split, one gate at a time, and never loosen a limit of `TestSchoolOutcomes12`; `checks/school-pupil-asleep.sh` does not exist yet, the pupil-asleep item must create it.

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
