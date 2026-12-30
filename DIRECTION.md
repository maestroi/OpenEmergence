# Direction

**Focus:** M10 release play only: build as the README says, follow TRY-IT.md step by step at 1280x800 and 390x844, then play a new village until a school stands and a child has learned to write there. Pre-play gate: `go build -o /tmp/opencode/oe ./cmd/openemergence && sh checks/school-page.sh && sh checks/school-docs.sh`; every fault found becomes a `- [ ] fix: ...` item with its own check, run before the play repeats.
**Parked:** The M1 economy ratchet's full `go test ./internal/sim ./internal/llm -count=1` leg stays as a DONE-gate bullet (hours allowed there) — do not weaken it to fit a 10m item check. The seed-7 hunger fault and top-level help fault in LATER.md stay set aside. No release, tag or version bump (GOAL.md asks for none).
**Watch:** Recorded failures go stale: families-wa-fixes, G3M6 and school-docs all failed in the loop's last record and all passed on this review's single re-run, after their fixes landed. Re-run a recorded failure once before filing anything on it — and never file a bare re-run for a near-threshold flake like G3M6.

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
