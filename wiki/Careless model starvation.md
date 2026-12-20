# Careless model starvation (goal-3 M5 / GOAL outcome 6)

GOAL outcome 6: a fake that never answers `eat` (always `gather`/`move_to`) must not starve the
village — 10/10 alive after 3 game days (`sh checks/G3M5.sh` gates tick ≥ 440, all health > 0,
`deaths[]` empty).

- **verified (GOAL.md — the game's own rules):** hunger +1/tick cap 100, start hunger 20 / carry 3,
  eating −30 ("eating one lowers hunger by 30"), routine eat needs hunger > 70 **and food carried**,
  routine = eat + sleep only, hunger > 90 with no food carried is a **decision** (the model's),
  health −1/tick above hunger 90, death at 0. Also cited by [[Model client and fallback]] (GOAL
  L24/L25/L29).
- **verified (our build, live measurement 2026-12-20, seed 1, serve + the G3M5 fake):** max carry
  never exceeds 3 — `gather` is refused with no adjacent bush ("careless model, no bush" in the
  feed), `move_to ""` is refused (invalid target → idle); routine eating fires 3× (carry 3→0,
  hunger cycles 44–71); first deaths land between tick 259 and 269; all 10 dead far before the
  check's tick 440. `sh checks/G3M5.sh` → `FAIL: villagers starved against the careless model`
  rc 1. `deaths[]` is absent from `/api/state` (null) — that surface is real missing M5 work.
- **verified (arithmetic on the pinned rules):** max survival ≈ (90−20) hunger ticks + 3×30 meal
  relief + 100 health ≈ tick 260 < 440. Every food source needs a valid model action (bush:
  adjacency + gather; field: plant + 288 ticks; give: carry). With a model that only issues
  impossible actions, food never arrives and death is forced.
- **ruled out (each contradicts GOAL):** engine-side forage routine (GOAL "Routine" is eat+sleep
  only; hunger > 90 no-food is a decision — the model's); lenient `move_to ""` → nearest bush
  (GOAL target spec lists name/place/`"x,y"`; goal-2 refusal semantics "a decision, as in goal 2"
  → idle); changing hunger rate / carry / EatRelief (the game's pinned rules, goal-1/2 GOAL
  L24/L25); fallback-with-gather (goal-2 L29 fallback has no gathering — [[Model client and
  fallback]]; and fallback actions never move, so a bush is unreachable anyway).
- **theory (lead's intent):** outcome 6 mirrors the 2026-12-19 measurement where villagers carried
  2–7 berries (gathering worked; the model simply never said `eat`). The check's empty-target fake
  is stricter than that measurement — it issues no actionable action at all — so under the check as
  written no GOAL-conforming product can pass. If outcome 6 is to be gated, the fake likely needs
  actionable actions (e.g. a real bush target); that is a lead/check decision, not a product fix.

Status: M5 premise false as written (reported 2026-12-20); `deaths[]` + feed death lines remain
genuinely missing and would be needed whatever happens to the survival assert.