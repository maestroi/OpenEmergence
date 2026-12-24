# Replay parity limit — sync stub plans never ride the save

**The limit (verified in code):** a stub world's day plans are set
synchronously through the engine's Planner path (`internal/sim/engine.go`,
"No plan: a Planner answers"), which never appends to `planLog` — only the
`PlanArrivals` handler does. So a full-history save of a stub world carries
no plans, and a replay (which rebuilds from the seed and re-applies recorded
decisions) cannot re-run the plan flow: the replayed villagers live without
the plans the recorded run lived with. LESSONS has carried this since
goal-5: "Sync stub plans are NOT recorded — only serve+model saves and
autosave windows replay cleanly." Goal-5's replay outcome (GOAL outcome 8)
is measured on serve+model+autosave-window saves, which do replay exactly —
the limit never bound them.

**Why it bites now (our build, measured 2026-12-24):** main's
`TestRulesFileReplays` (0b0afd8) replays a full-history stub world. On main
it passed by setup luck — a no-rules-file probe of main's own tree diverged
at tick 251 (our build of origin/main). On the merged tree, seed 1 @300
ticks: eat_relief 30/40/60 and carry_cap 5/9 diverge (ticks 163/283/260/224/
224); eat_relief 70 replays exact (differ=0). The test's config was
re-recorded to 70 with the promise intact (a broken recording fails the
count leg, a broken replay fails this one).

**The gate (2026-12-24, T4 reproduce):** `checks/G6T4ReplayExact.sh` — seeds
1-3 at 300/1440/4320 ticks under the default rules, `rules/thriving.json`,
`shifts` 0 (0.5.4-standard), `eat_relief` 40 and `carry_cap` 5 (45 pairs, ~23s)
— red until the fix lands (CHECKS.md "T4 replay-exact gate").

**The limit moved with the T3 merge (our build, measured 2026-12-24 on
ac287b5):** the merged jobs engine's default/`eat_relief` 40/`carry_cap` 5/
`thriving` worlds all answer `replay ok` (the pre-merge default 224 and
eat_relief 283 divergences are gone), but the 0.5.4-standard `shifts` 0 worlds
diverge on 8 of 15 — seed 1 @300 `tick 224 differs`, also seed 1 @1440/@4320,
seed 2 @1440/@4320, seed 3 @300/@1440/@4320. The defect is the same (setup
luck: which config's plan flow exposes it), only the reproducing config moved.

**The mechanism (our build, measured):** with the eat_relief-40 config the
first observable divergence is tick 283 — Otto in the original run gathers a
berry and eats (hunger 91→52) via the survival errand; the replayed Otto's
errand does not fire (idle, hunger 92). Underneath, the worlds diverged
earlier in state `StateHash` does not cover: a temporarily widened hash
(path endpoints, sleeping, workKind, planIdx, gatherIntent) first differed
at tick 1 — the original's plan had advanced to step 1, the replay's plan
was cleared. `StateHash` covers neither plans nor paths (verified by reading
`internal/sim/sim.go`), so the plan-flow divergence is invisible until an
action exposes it.

**The real fix (theory, not landed):** record the synchronous plan in the
save and let a replay re-set it through the arrival handler without the
extra ask the handler fires for async plans — engine surgery on the goal-5
parity machinery (M6/M7, autosave windows, the tamper clause) with its own
regression surface. Parked after the merge increment; if a future check
fails on stub full-history replay, this page is the diagnosis.