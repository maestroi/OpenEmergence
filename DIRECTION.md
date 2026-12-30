# Direction

**Focus:** Nothing left to plan: PLAN.md has no unchecked or blocked items (M1-M10 all closed, both stale done-gate regression items deleted) and this run re-verified on current HEAD — `GOFLAGS=-timeout=30m ./verify.sh` -> verify: OK (sim 576s), the M1 economy ratchet CHECKS version passes in 1.4s (survivors 39, house >= 1), and the prebuilt `./openemergence` serves and prints `VERSION`. The DONE gate re-runs every CHECKS.md bullet with hours to spare.
**Parked:** The seed-7 hunger fault and top-level help fault in LATER.md stay set aside. No release, tag or version bump (GOAL.md asks for none).
**Watch:** Recorded gate failures go stale fast: the `.git/openloop-gate-failures-*.md` files predate the CHECKS.md retirements and the main merge, so their `survivors: 10` / whole-package-test legs can no longer hold on the correct product. Spot-check the cheap legs on current HEAD before filing anything on a recorded failure.

**Rulings:**
- The teacher sleeps at home like everybody else; sleeping at the school is ruled out, also when mornings get tight. M3 lists what may be tried instead, in order.
- Who would pass hunger 90 before noon eats before going to school. This is worked out from hunger and time, it is not a new rule in the admin panel.
- "4 of 10 days" counts home days too, three for one morning. A child that has been at school shows the school line, never both lines.
- A pupil is an older child with at least one morning, or some minutes today, at a standing school. The teacher keeps the pupils' names in its panel until the next morning's choice.
- The discovery counts only where the rule can work: old saves and worlds with `care` 0 stay at 10, new worlds have 11. Older checks change only that number.
- Examples in TRY-IT are read by their check from the guide itself; no check has a villager's name written into it.
- An item's check tests what the item adds. `./verify.sh` and the older checks run at the end; `internal/sim` alone takes over 8 minutes, so no item's check runs that whole package.
- GOAL.md asks for no release, so M9 is a docs item and there is no release prep. The branch ends ready for a pull request.
- TRY-IT keeps the day-400 families line `7 alive · 13 died out` (no `9 alive · 11 died out`): the school rewrite dropped it and `families-wa-fixes` fails on that grep only, its live counts leg passing, so M9 restores the line rather than filing a separate fix.
- The M1 economy ratchet CHECKS bullet is the headless seed-1 4320 run only (survivors >= 16, house >= 1); its whole-package `go test ./internal/sim ./internal/llm` leg was trimmed because that duplicate run past the 10m item limit, and the tests live in `./verify.sh` alone. Done-gate regression items whose checks are retired in CHECKS.md or trimmed to a `verify.sh` leg are deleted, not re-run via `openloop gate` — the gate-failure files predate the retirements and the main merge.
