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
  `Name: skipped <action> (refused by the engine)` and ends the chain, as in
  goal 2; a finished plan clears and the ask ends; a planner answers a free
  ask — no decision, no slot — and an invalid plan triggers a decision
  instead). Re-plan clears keep a plan from carrying a villager past its own
  need: 06:00/22:00, spawn, hunger/energy crossings, a walk's arrival, a new
  adjacency (both villagers), a need that outlives its action.
- **replay parity is the hard rule** (measured, not assumed): a replay hands
  recorded decisions to the engine one ask at a time, so a finished plan must
  RETURN out of askMany — chaining into a fresh plan inside the same ask
  records more decisions than the replay consumes and replay says `tick N
  differs`. The earlier "sleep guard" (hold non-sleep steps while sleeping +
  hungry) broke parity the same way (a held ask records no decision while the
  replay consumes the next one); replaced by `[sleep,sleep,sleep]` night
  plans — evening meetings leave sleepers asleep, the 06:00 re-plan wakes
  them. Instant steps (eat/gather/plant/harvest) still chain; move_to/sleep/
  talk/give end the ask.
- **Stub.Plan** (`internal/llm/plan.go`, llm.go untouched): mirrors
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
- **ruled out** (measured): exhaustion→continue in askMany (parity risk,
  7/10 at best in A/B); gather×3 on the hungry walk (8/10, chaotic);
  arrival re-plan alone without the meeting/need clears (8/10 — villagers
  starve walking to bushes with carry 0 past hunger 90); stocking gated at
  StockCap=5 (9/10 — long walks outrun the pantry).
