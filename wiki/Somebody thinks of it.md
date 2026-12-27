# Somebody thinks of it

goal-9 M10 — the first invention comes out of a fire. [[Fire burns down]],
[[Fire fought with water]], [[Fire in the report]].

- **verified (spec)** — GOAL.md "What an idea is": after a fire each adult
  who carried water has a chance to think of the well, higher with more
  intelligence; with `people` 0 everybody has the same chance; after the third
  fire that people fought, one of them does for certain. Knowledge belongs to
  people; `knows` is one short list per person with "well" as its only entry.
- **verified (our build)** — `internal/sim/well.go`: `knowsWell(i)` (living
  and holding "well"), `learn(i)` (adds "well" once), `ideas()` called from
  `endFireLine` right after the `FireRecord` append and before the helper
  reset (so `poured` still tells who carried water, whatever ended the fire —
  water, rain, `disasters` 0, ruin). Each living adult carrier who does not
  know yet rolls `dice(1000, "idea", tick, i) < idea_chance * points`, points
  the intelligence with `peopleOn()` and 5 for all without. If then nobody
  living knows and at least the third record with `Fought` > 0 (counting this
  fire), the cleverest carrier among `poured` > 0 learns, ties to the lowest
  index; the line is `<name> fought the fire and thought of a well.`; no
  carrier, no idea. Test `TestWellIdea` green (0.10s).
- **verified (our build)** — the rule `idea_chance` (Default 10, 0-1000) sits
  at the registry end after `fire_deaths`; the registry ships 72 numbers now
  (README/TRY-IT re-counted). `Villager.Knows` is saved as `knows,omitempty`,
  hashed in `hashFire` (which runs only once a fire has started, so a fireless
  world keeps the old hash), and goes away with the person: `clearGraves`
  replaces the `Villager` and `settle` overwrites the place, so neither leaves
  knowledge to the next. `villagerJSON` carries `knows`, omitted when empty;
  the page line for it is M13.
- **theory** — `poured` resets at every fire end, so the certain idea at fire
  n weighs only fire n's carriers; a carrier who poured in an earlier fire
  does not compete. Follows from the reset order in `endFireLine`.
- **ruled out** — an idea without a fire: `ideas()` has no other caller, so
  "without a fire nobody ever knows" holds by construction (test leg 1).