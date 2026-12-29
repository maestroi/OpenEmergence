# Focus line — what comes first for a villager

Goal-6 M2a (GOAL "How a person uses it"): tapping a villager shows **what
comes first for it now and why** — `hungry (82): walking to the storehouse,
23 food there`, `building the house: fed, food for 3 days in store`; the
villager list shows the same in short.

## Where it lives

- **our build: `internal/sim/focus.go`** — `World.Focus(i) Focus{Full, Short}`
  computes the line from world state. T3c (2026-12-24): the body first —
  hungry (`Hunger >= 70`, `HungerRoutineAt`) → the GOAL food-errand line;
  night/energy<20 → `sleeping`; child → `playing` — then, in the shifts world
  (`shiftsOn`), the chosen work named with the job: `farmer: harvesting the
  field, food for 3 days in store` (`jobReason` per `ShiftJobs`: farmer/
  forager/fisher/woodcutter/quarrier/builder/hauler; Full = `<job>: <reason>,
  <store>`, Short = the job). In the ask-driven world (shifts 0) the GOAL
  stub order applies below the body: `stockDays < 2` → `keeping the village
  fed`; an open site → `building the <kind>`; a home → `spending time with
  family`; else `stocking the store`. The hungry reason names the current
  action (eat/gather/harvest/fish/take/deposit/move_to with the path's
  destination classified: storehouse footprint, bush, field, water, open
  site) or the soonest-reachable source (carry → storehouse `Food+Fish` →
  nearest berry bush → ripe field → water). Reason clause `fed, food for N
  days in store` reuses `stockDays`/`eat_relief`. Dead villager → `gone:
  died on day N`.
- **our build: `/api/state`** carries `focus:{full,short}` per villager
  (`focusJSON` in `cmd/server.go`, `stateOf`); `Full` is the panel line,
  `Short` the priority alone. The panel itself is M2b (`web/app.js` reads
  these keys; G6M2 leg 3 asserts via `tools/oe-mapshot`).
- **our build: `run`** prints `focus: <Name>: <full>` for every villager the
  feed named (collected in `runTo`'s event callback, printed after the last
  tick). `checks/G6M2.sh` leg 1 greps
  `^focus: [A-Za-z]+: (hungry \([0-9]+\)|building the house)` — the hungry
  form satisfies it; `building the house` needs an open site (stone stock),
  which a 1440-tick seed-1 run does not reach.

## Verified

- **verified** (GOAL.md is the reference for this original game): the two
  example lines and the priority order are GOAL.md L6/L28-33 verbatim; the
  implementation mirrors them.
- **our build:** seed 1 @720 prints e.g. `focus: Tomas: hungry (88): walking
  to the storehouse, 22 food there` and `focus: Bea: hungry (70): eating what
  it carries` (`oe run --seed 1 --ticks 720 | grep '^focus:'`);
  `TestG6M2aFocusLine` asserts the hungry format, the state JSON keys and the
  run lines (item check rc 0).
- **our build (M1a, 2026-12-29):** commit `e531b99` (school faults) moved the
  night rung above hunger, so a midnight state (seed 1 @1440) could never show
  `hungry (…)` and `TestG6M2aFocusLine`/`TestG6M2bFocusPanel` failed while the
  rest of the non-sim suites passed (4m19.6s, no timeout). Fix in the product:
  rung order is school (daytime only) → hunger → night, restoring the
  pre-`e531b99` order; `TestSchoolFocusHungryAtSchool` still passes. The
  shared old-world pins (`oldWorldRules`/`pinOldWorld`) also now set
  `school` 0 (GOAL Done means); measured a no-op at tick 1440 (same hash).
- **our build (T3c, 2026-12-24):** `TestG6T3FocusNamesTheJob`
  (`cmd/openemergence/g6t3c_focus_job_test.go`) pins the default world's
  job-named lines (farmer + forager found in 1440 ticks; full/short shape;
  desktop + phone render through `tools/oe-mapshot`) and that the ask-driven
  world never names a job. G6M2.sh leg 1 re-recorded in the same increment:
  the thriving default's seed-1 t1440 run ends at night — every line
  `sleeping: …`, 0 GOAL-form lines (measured at HEAD~1 too, so the golden was
  stale from T3a's well-fed defaults) — the leg now pins the pre-T3a rules
  (shifts 0, cap 100, fish 1, as G4M6.sh); assertion unchanged,
  `sh checks/G6M2.sh` → PASS all four legs.
- **theory:** M2b's panel/list rendering is the remaining M2 work; G6M2 leg 2
  (`jq` over a live serve) should pass on the `focus:{full,short}` shape —
  not run yet (M2 item).

## Ruled out

- Nothing here; the focus line is pure state readout — no decision, feed,
  metrics or state-hash change rides it (verify green on the increment).

Related: [[Villager panel]], [[Stub day plans]], [[Checks yardstick]]
