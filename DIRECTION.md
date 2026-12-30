# Direction

**Focus:** M9 docs: `sh checks/school-docs.sh && grep -q '7 alive · 13 died out' TRY-IT.md && ! grep -q '9 alive · 11 died out' TRY-IT.md` (checks/school-docs.sh does not exist yet; TRY-IT.md currently lacks the day-400 line, failing families-wa-fixes on that grep only).
**Parked:** M10 until M9 closes. The M1 economy ratchet's full `go test ./internal/sim ./internal/llm -count=1` leg stays as a DONE-gate bullet (hours allowed there) — do not weaken it to fit a 10m item check. The seed-7 hunger fault in LATER.md stays set aside.
**Watch:** G3M6 sits in its documented 45% flake band, but two consecutive failures mean file one fix, not another bare re-run. Docs rewrites drop lines other checks need: the school TRY-IT rewrite dropped `7 alive · 13 died out`, failing `families-wa-fixes` on the doc grep only (its day-400 counts leg passed) — M9 now restores it.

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
- The M1 economy ratchet's whole-package `go test ./internal/sim ./internal/llm -count=1` leg is a CHECKS.md bullet run by the DONE gate, which has hours; the 10m limit binds item checks only, so no speed fix and no dropping `-count=1` or the whole-package leg to fit 10m.
