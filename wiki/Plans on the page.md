# Plans on the page (goal 3 M2a)

GOAL.md "Day plan" + "What the model is told" is the reference: each
morning a villager gets a day plan (`{"goal": "...", "steps": [{"action",
"target", "why"}, ...]}`, 3–6 allowed actions), and the page shows it. M2a
is the surface rung: `/api/state` carries each villager's plan, the selected
panel shows the plan with the current step marked, the feed prints the
morning plans line and `(routine)` marks, and the model panel says `stub`
with no model URL.

## Facts

- **verified (our build: `TestPlanSurface`, green 2026-12-20)**:
  `/api/state` per villager `plan:{goal,steps:[{action,target,why}],current}`
  (`current` −1 when none) and top-level
  `model:{mode,open,waiting,avg_reply_ms,shares:{model,routine,fallback}}`;
  `mode` is `"stub"` with no model URL, `"model"` with one. `shares` come
  from `sim.ModelShares()` (the last completed day's recorded decisions and
  routines; the day under way before the first completes). `open`/`waiting`
  are in-flight requests, `avg_reply_ms` is measured by `askTracker`.
- **verified (our build: real `web/app.js` via `tools/oe-mapshot`)**:
  `renderSel` prints `Plan: <goal>` and `  1. action target — why` lines
  with `> ` on the current step only; `#model` shows `stub` (or
  `model N% · routine N% · fallback N% · open N · waiting N · N ms`),
  updated each poll.
- **verified (our build: `HTTPClient.Plan` + `run`/`serve` with a fake
  OpenAI server)**: plan requests carry `max_tokens` 600 (decisions 300) and
  the plan prompt asks for the `{"goal","steps"}` JSON; the reply is
  validated (goal, 3–6 allowed actions); targets accept a string (name,
  place name like `bush 31,18`, tile `"x,y"`), `[31,18]` or
  `{"x":31,"y":18}`, normalised to `"x,y"`. An invalid plan triggers a
  decision instead; an invalid decision falls back.
- **verified (our build: serve)**: the plan ask runs in the background like
  a decision — `asyncBrain.Plan` returns `sim.ErrPlanPending`, the waiting
  villager keeps its current action (no routine overrides it), the plan
  lands at its arrival tick (`PlanArrival`), prints `Name plans: <goal>
  (model)` in the feed and runs its steps. Headless `run` stays synchronous.
- **ruled out / dead ends**: overwriting `llm/plan.go` (the stub's plans)
  broke the stub Planner silently — the new HTTP plan code lives in
  `llm/plan_http.go`. A pending plan ask must count as the tick's ask slot,
  or the routine layer puts the waiting villager to sleep (feed events while
  waiting — `TestParallelBackgroundedAsks` caught it).
- **our build: check** `sh checks/G3M2.sh` → PASS (all checks) on
  2026-12-20: stub serve + fake serve (model plan line, invalid-plan
  fallback) and `TestPlanSurface`.
- **re-recorded 2026-12-25 (done-gate part 2)**: the yardstick's two serve
  legs pin the pre-T3a ask-driven world via `--rules` (shifts 0 / cap 100 /
  catch_fish 1 — the `oldWorldRules` pin). **verified** (our build: the
  jobs-engine default world announces plans but never runs their steps —
  `plan.current` stays -1 — and sends no 300/600 requests at all, only
  max_tokens-80 choice replies; measured 2026-12-25). The plan-step surface
  this gate measures lives in the pinned world; on the default world the M2
  surface is the focus line + job (T3 item 3), gated by `sh checks/G6M2.sh`.
  `TestPlanSurface` (parse contract) still rides the default world. PASS rc 0
  with the pin.
