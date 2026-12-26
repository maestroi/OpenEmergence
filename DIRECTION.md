# DIRECTION — goal 9, "fire and the well"

**Focus:** the items of PLAN.md, top to bottom, starting with M13 (wells on the page — extend `checks/G9page.sh` with the mode `well` as the item names it: a save with a finished well and a knower served on 8937/9337, the well/site/villager texts really tapped, the sprites and panels told apart at 1280x800 and 390x844 by day and at night, then look at the pictures yourself); proof `sh checks/G9page.sh well`.
**Parked:** writing and books, other disasters, forest fires, a fire brigade job, new questions to the model, exact balance; `disasters` stays default 0 until M14.
**Watch:** old hashes — never add a field to something printed with `%+v` into the hash (the `SeasonStat` rule; `DayStat.Wells/Knowers` stay out, and M16's `ruins`/`oldest_ruin` must too) — and people or lists that keep a building by its index.
**Watch:** wiki/State of M5.md and State of M6.md are the goal-4 (births) and goal-5 (AI net) milestones, NOT goal 9's M5/M6 (closed and archived) — their items owe no rewrite from goal 9's pages.
**Watch:** the loop's static "these checks re-run other checks" analysis is a false positive here (re-verified again 2026-12-26 after M12: `donegate.sh` invokes no other script, `G7release.sh` only lists the pins and greps `ci.yml`); no speed item is owed.
**Watch:** hand-run serve/decode jobs belong to `tools/oe-probe`, `oe-mapshot`, `oe-metrics`, `naturesweep` and `checks/G9page.sh`; the `func`/`python3 -` counts since the last review are one-off inspections, not one job repeated — sessions drive the existing tools, no tool item.

**Rulings:**

- **The plan stands.** Its items are to be built as written, and not reopened, split or reordered without a failing check.
- **Off until M14.** `disasters` has default 0 while it is built and becomes 2 in M14, so the older tests stay green on the way. New state enters the hash only once a fire has ever started.
- **One fire at a time**, which may hold several buildings. Its limits are those of the current level. A fire started by the button at level 0 has the limits of level 1; going from above 0 to 0, or `fire` or `evolve` to 0, puts any fire out.
- **A burning building stays `Done`** and is only not `usable()`. A ruin is `Done` false with `Task` "ruin", and is cleared like a demolition that gives nothing back. New homes and stores come through the normal wish for them.
- **"Half of the homes"** is counted from the start of each fire. What may not burn does not catch fire; the button then says why.
- **Victims are adults only.** Whether a fire can kill is rolled when it starts, and somebody dies only when a building collapses.
- **Knowledge** is `knows`, a list of names per villager with "well" as its only entry. A well needs a living person who knows to be begun, but not to be finished or used.
- **Numbers are rules and first guesses.** They change only when an outcome fails; older outcomes that fail in M14 are met by tuning fire, never by weakening the old check.
- **Only exact pins of an older world** (hashes, paired comparisons) may set `disasters` 0 in old tests and checks.
- **Tag, release and merge are done by a person.** The release is proven locally by `checks/G9release.sh`.
- **Review 2026-12-26 (after M12):** M11 and M12 closed green and archived; 200 recorded checks pass, none failing; the two never-run entries are both stale item labels — the M1 one is the stale pre-archive label (its check `TestFireBurnsDown` is recorded green, not re-run, the earlier ruling stands) and the M12 one is the just-archived item, which had no CHECKS.md bullet: its check `TestWellKnowledge` was run once by this review → PASS (1.35s) and the bullet is added, so the DONE gate covers M12; no wiring gap, no failing check, PLAN.md changed nothing (fix items barred by the standing unchecked `[ux]` item, re-run analysis re-confirmed false, `func`/`python3 -` counts trivial — no tool item); Focus moves to M13.