# DIRECTION — goal 9, "fire and the well"

**Focus:** M13 as rewritten — the `renderSel` `Knows · how to build a well` line plus mode `well` of `checks/G9page.sh` on a save recipe that really yields a finished well and a knower (seed 1, `disasters` 2 with defaults, 200/300/400 days, raise `idea_chance` if needed); proof `sh checks/G9page.sh well`.
**Parked:** writing and books, other disasters, forest fires, a fire brigade job, new questions to the model, exact balance; `disasters` stays default 0 until M14.
**Watch:** old hashes — never add a field to something printed with `%+v` into the hash (`DayStat.Wells/Knowers` and M16's `ruins`/`oldest_ruin` stay out); wiki/State of M5/M6.md are goal-4/5 milestones, not goal 9's M5/M6; the loop's "checks re-run other checks" analysis is a false positive (G8release.sh re-confirmed today: its `checks/` mentions are pin greps, no script invokes another; verify.sh OK); the M13 recipe dead end is recorded in wiki/Wells on the page.md — do not retry level 3 / `fire_chance` 300 on seed 1.

**Rulings:**

- **Off until M14.** `disasters` has default 0 while it is built and becomes 2 in M14, so the older tests stay green on the way. New state enters the hash only once a fire has ever started.
- **One fire at a time**, which may hold several buildings. Its limits are those of the current level. A fire started by the button at level 0 has the limits of level 1; going from above 0 to 0, or `fire` or `evolve` to 0, puts any fire out.
- **A burning building stays `Done`** and is only not `usable()`. A ruin is `Done` false with `Task` "ruin", and is cleared like a demolition that gives nothing back. New homes and stores come through the normal wish for them.
- **"Half of the homes"** is counted from the start of each fire. What may not burn does not catch fire; the button then says why.
- **Victims are adults only.** Whether a fire can kill is rolled when it starts, and somebody dies only when a building collapses.
- **Knowledge** is `knows`, a list of names per villager with "well" as its only entry. A well needs a living person who knows to be begun, but not to be finished or used.
- **Numbers are rules and first guesses.** They change only when an outcome fails; older outcomes that fail in M14 are met by tuning fire, never by weakening the old check.
- **Only exact pins of an older world** (hashes, paired comparisons) may set `disasters` 0 in old tests and checks.
- **Tag, release and merge are done by a person.** The release is proven locally by `checks/G9release.sh`.
- **Review 2026-12-26 (after the M13 dispute):** the M13 session's real runs proved its save recipe false (seed 1 at `disasters` 3 / `fire_chance` 300 goes extinct before a well: 13 knowers 0 wells at 100 days, extinct at 200/300 — wiki/Wells on the page.md); M13 rewritten to GOAL outcome 4's calibration (`disasters` 2, defaults, seed 1, 200/300/400 days, `idea_chance` fallback), page assertions and check `sh checks/G9page.sh well` unchanged — a bad item number, not a product defect. The never-run M1 gate label stays stale (its check `TestFireBurnsDown` is recorded green). verify.sh OK, 201 recorded checks pass; no fix item (the unchecked `[ux]` bars them); no speed item (re-run analysis false positive).
