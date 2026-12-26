# DIRECTION — goal 9, "fire and the well"

**Focus:** the items of PLAN.md, top to bottom, starting with M8 (fire can kill — `Deadly`/`Trapped` at start, a collapse kills the trapped or a helper within 1 square within the level cap, the transient `w.burned` map into the `Tick` death block, no new `SeasonStat` field); proof `go test ./internal/sim -run '^TestFireDeaths$' -count=1 -v | grep -q '^--- PASS: TestFireDeaths'`.
**Parked:** writing and books, other disasters, forest fires, a fire brigade job, new questions to the model, exact balance; `disasters` stays default 0 until M14.
**Watch:** old hashes — never add a field to something printed with `%+v` into the hash, such as `SeasonStat` (M8 touches this directly) — and people or lists that keep a building by its index.
**Watch:** wiki/State of M5.md and State of M6.md are the goal-4 (births) and goal-5 (AI net) milestones, NOT goal 9's M5/M6 (closed and archived) — their items owe no rewrite from goal 9's pages.
**Watch:** the loop's static "these checks re-run other checks" analysis is a false positive here (re-verified 2026-12-26: `donegate.sh` runs only `sh -n`; G7release/G8release/G6M10 only grep the others as version pins); no speed item is owed.
**Watch:** hand-run serve/decode jobs belong to `tools/oe-probe`, `oe-mapshot`, `oe-metrics`, `naturesweep` and `checks/G9page.sh` — the python3/ok counts since the last review are one-off validations (YAML pins, metrics reads) the existing tools cover; sessions drive those, not hand-rolled polls; no tool item.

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
- **Review 2026-12-26 (after M6+M7):** M6 and M7 closed green and archived; 195 recorded checks pass, none failing; the one never-run entry is the stale pre-archive M1 label (PLAN-archive.md line 5, `[x]`; its check `TestFireBurnsDown` is recorded green in CHECKS.md) — not re-run; `./verify.sh` run once → `verify: OK` RC=0; PLAN.md changed nothing (no wiring gap, no failing check, fix items barred by the standing unchecked `[ux]` item, speed analysis re-confirmed a false positive, no tool item — the hand-run python3/ok counts are one-off validations and the existing tools cover the repeat jobs); Focus moves to M8.