# Choice prompt

The live model-decision path is `choicePrompt` (internal/llm/choose.go) over
`sim.ChoiceView` (internal/sim/shift.go) — the jobs engine's morning/evening/
again choice (T3 item 1: main's jobs system wins in how villagers choose
work). The older `userPrompt`/`planSystemPrompt` paths (internal/llm/llm.go)
remain for the decision/plan surfaces those tests pin, but a `run`'s model
decisions go through `HTTPClient.Choose`.

- GOAL.md "What comes first for an AI" keeps goal 5's list on the live prompt:
  hunger, energy, health, the food carried, the nearest food known with its
  distance, the village's stock and days, and what it may do. The T3 merge
  dropped carry/distance/stock/actions (the M6a capture gate went red).
  **verified** (GOAL.md reference; our build: the g5fake `--capture` body of a
  200-tick run carries hunger/energy/health/carry/distance/stock/days/actions,
  2026-12-25) — fixed in the same increment: `ChoiceView.Carry` +
  `NearestFood{,X,Y,Dist}` filled by `sim.nearestFoodSource` (the same source
  set as `nearestFoodTiles`: bush with berries / ripe field / storehouse with
  food), prompt lines "Carry: N food in hand.", "Nearest food: … — distance N
  steps.", "stock food for X days", "Actions: …" (system: "one of the
  actions"); `choose_test.go`'s evening golden re-recorded Options→Actions.
- A choice reply is `{"do","why"}`; a reply whose `do` is not in the slot's
  options (the always-idle `checks/fixtures/g5m6.json` answers
  `{"action":"idle"}`) is invalid and the stub's choice takes over
  (`applyChoice` drops it, the choice stays due). **verified** (our build: the
  net-off g5m6 run logs 0 `starved` lines and ends 27 alive, 2026-12-25).
- **ruled out**: the goal-5 live demo "an always-idle model starves the
  village" — on the jobs engine the model only picks a job, the body eats and
  sleeps by itself, and no job choice starves the seed-1 map (prepared deaths
  are the only ordinary death source, LESSONS). The net's rescue is pinned by
  the prepared-world boundary tests, not by a run.
- The gate parser truncates a retirement's `<new>` at the first `)`: a bullet
  name containing parentheses (e.g. "M6b safety net rescues (T2 floor)")
  cannot be `<new>`; name a paren-free active bullet. **verified** (the loop's
  own error output, 2026-12-25).

Related: [[T3 merge jobs system]], [[Fake model server]], [[Stub day plans]]
(the retired ask-driven predecessor), [[Death report]].