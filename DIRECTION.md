# DIRECTION — goal 9, "fire and the well"

**Focus:** goal met — DONE written 2026-12-27 (never-run M1 gate `go test ./internal/sim -run '^TestFireBurnsDown$' -count=1 -v` → PASS 3.39s; the loop's other 208 checks recorded green). No increments remain; the only act left is the person's: merge the PR and push tag v0.11.0 (release proven locally by `sh checks/G9release.sh`).

**Parked:** nothing — the plan is exhausted; do not invent work. If the DONE gate ever goes red, fix that check's cause, nothing else.

**Watch:** the loop's re-run "speed" analysis is a verified false positive (the release scripts grep pin files, they never run the listed checks); the hand-run `sleep`/`curl`/`python3` jobs belong to `tools/oe-probe` and the G9fire/G9ci/G9release scripts, not new tools.

**Rulings:**

- **One fire at a time**, which may hold several buildings. Its limits are those of the current level. A fire started by the button at level 0 has the limits of level 1; going from above 0 to 0, or `fire` or `evolve` to 0, puts any fire out.
- **A burning building stays `Done`** and is only not `usable()`. A ruin is `Done` false with `Task` "ruin", and is cleared like a demolition that gives nothing back. New homes and stores come through the normal wish for them.
- **"Half of the homes"** is counted from the start of each fire. What may not burn does not catch fire; the button then says why.
- **Victims are adults only.** Whether a fire can kill is rolled when it starts, and somebody dies only when a building collapses.
- **Knowledge** is `knows`, a list of names per villager with "well" as its only entry. A well needs a living person who knows to be begun, but not to be finished or used.
- **Numbers are rules and first guesses.** They change only when an outcome fails; older outcomes that fail in M14 are met by tuning fire, never by weakening the old check.
- **Only exact pins of an older world** (hashes, paired comparisons) may set `disasters` 0 in old tests and checks.
- **Tag, release and merge are done by a person.** The release is proven locally by `checks/G9release.sh`.
- **Review 2026-12-26 (after the M13 dispute):** the M13 session's real runs proved its save recipe false (seed 1 at `disasters` 3 / `fire_chance` 300 goes extinct before a well: 13 knowers 0 wells at 100 days, extinct at 200/300 — wiki/Wells on the page.md); M13 rewritten to GOAL outcome 4's calibration (`disasters` 2, defaults, seed 1, 200/300/400 days, `idea_chance` fallback), page assertions and check `sh checks/G9page.sh well` unchanged — a bad item number, not a product defect. The never-run M1 gate label stays stale (its check `TestFireBurnsDown` is recorded green).
- **Review 2026-12-27 (plan exhausted):** no unchecked or blocked items; the one never-run check (`TestFireBurnsDown`, the M1 gate label) ran once fresh → PASS 3.39s, closing the stale-label clause above; all 208 recorded checks pass, every GOAL outcome 1-10 and ACCEPTANCE M1-M19 is met, so DONE was written. No fix, speed or tool item (supersedes the 2026-12-26 after-M18 review ruling, whose "devops next, M19 after" is done).
