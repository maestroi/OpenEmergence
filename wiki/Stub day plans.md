# Stub day plans (goal 3 M1a)

GOAL.md "Day plan" is the reference: the stub makes day plans from the rules
it already follows (gather when food is low, farm when the field is ready,
visit a friend); the engine holds each villager's plan (a goal and 3–6
steps), runs its steps in order, skips a refused step and notes it in the
feed, and asks again when a step fails or the plan is done. Metrics gain
`classes` and `asks` (PLAN Contract); `run --seed 1 --ticks 1440 --metrics
m.json` exits 0 with plan-step actions counted.

## Facts

- **our build: verified** (`internal/sim/plan.go`: `PlanStep`/`Plan`/
  `Planner`, `validPlan` = goal + 3–6 steps of allowed actions, `Plan(i)`,
  `Classes()`, `AskCounts()`; `engine.go` askMany: a held plan runs its
  current step — one recorded decision, one ask slot; a refused step feeds
  `Name: skipped <action> (refused by the engine)` then asks one decision;
  a finished plan clears and asks one decision; a planner answers a free
  ask — no decision, no slot — and an invalid plan triggers a decision
  instead — M1b-2's ask rules, [[Ask budget]]; `engine.go` M1a/M1b-2).
  Re-plan clears: the 06:00
  clock and spawn ask day plans, a day wake after 06:00 asks again, and a
  nap ends when energy recovers (`EnergyWakeAt=30`); 22:00 is not an ask —
  the routine sleeps the night.
- **replay parity is the hard rule** (measured, not assumed): a replay
  hands recorded decisions to the engine one ask at a time; `brainIsRecorded`
  lets a replay drain every recorded decision in order while a live brain
  ends the ask on a non-instant action. A finished plan must NOT chain into
  a fresh plan inside one ask (it records more decisions than the replay
  consumes: `tick N differs`). The earlier "sleep guard" broke parity the
  same way; replaced by `[sleep,sleep,sleep]` night plans. Instant steps
  (eat/gather/plant/harvest) still chain; move_to/sleep/talk/give end the
  ask for a live brain. Since the M6 re-verify (2026-12-20) the save also
  records every landed plan arrival (`plans[]`, invalid ones too) and
  `replayBrain` re-runs the engine's arrival handler from it — without it an
  invalid plan ask's pending decision slot diverged at tick 2 (routine slept
  the replay's villager; [[Save and load]] § Replay).
- **Stub.Plan** (`internal/llm/plan.go`; M1b-2 moved stub `decide()`'s talk
  on a meeting above the local bush/field work so friends form): mirrors
  `decide()`'s priority as the head step — eat, sleep (night head =
  `[sleep,sleep,sleep]`), gather when food is low (walk to the nearest
  berry bush, gather twice — carry stocked to CarryCap=10, not StockCap=5),
  farm when the field is ready, visit a friend — padded with local steps
  (stock the adjacent bush, talk, move to the field) and patrol last; talk/
  gather repeat under dedup, move targets deduped, pad to 3, truncate at 6,
  Source "stub".
- **verified** (TDD red-first, then green): `TestPlanSteps` (a: steps run in
  order with the arrival re-ask, b: refusal skipped + noted, c: finished plan
  cleared + re-asked, d: invalid plan → decision), `TestStubDayPlans` (shape
  + night steps[0]==sleep), `TestRunMetricsClassesAsks` (classes keys,
  plan_step>0, total==decision+plan, per_day==total/10 — no 80-cap pin,
  that's M1b's gate). Item check rc 0: survivors 10, plan_step 2400,
  asks.total 1509 at 1440 ticks. `./verify.sh` → verify: OK; seed 1 @10000
  stub plans: 10/10 alive, best relation 100, 34 gives, harvests 526.
- **model-first cadence (goal-3 M4b-1)** (our build: verified, TDD red-first
  — `TestFinishedPlanAsksModel` failed pre-fix with the routine sleeping the
  walk arrival, green post-fix): a brain implementing `ModelBacked() bool`
  makes its villagers model-first — an unusable day plan or a finished MODEL
  plan (source read BEFORE the plan is cleared; the nil deref that killed the
  first attempt) sets `modelFirst`, and before the routine layer the engine
  asks the model for the next decision (6-tick spaced, async-in-flight not
  re-asked, replay consumes the recorded decision at its tick via the `rec`
  path without owning the ask slot); an `idle` reply never wakes a sleeper.
  The stub is not model-backed — seed-1 metrics/goldens unchanged.
  **verified** (M4b-2, our build: TDD red-first — `TestFastFakeShare`
  measured model 33% vs routine 66% on the routine-filled day): the serve
  wiring now carries the mark through — `llm.HTTPClient.ModelBacked()` is
  true, `asyncBrain`/`trackingBrain` forward the inner brain's — so against
  the 0.5 s fake at 1× the model share is >70% and the feed marks the acts
  `(model)` (GOAL outcome 5's fast gate; G3M4's full yardstick stays M4c).
- **ruled out** (measured): exhaustion→continue in askMany (parity risk,
  7/10 at best in A/B); gather×3 on the hungry walk (8/10, chaotic);
  arrival re-plan alone without the meeting/need clears (8/10 — villagers
  starve walking to bushes with carry 0 past hunger 90); stocking gated at
  StockCap=5 (9/10 — long walks outrun the pantry).
