# State of M6 (goal 5: AI decides, net optional)

Items: M6a [x], M6b rung 1 [x] (`--safety-net` switch), M6b rung 2 [ ] (net rescues: zero `starved` on the net-on fixture run), M6 [ ] (`sh checks/G5M6.sh`). Waiting on M6: the [ux] AI-play item, then M7a/M7. No HINTS.md here; NOTES-archive's M6 hits are goal-3's auto pace (other ids) — excluded. Two failed sessions on rung 2: attempt 1 (aborted) and the premise-false attempt (tree restored to 2fc26fd; record 9ccdd5f).

## Target and today
- Target: fixture run (g5m6.json always-idle, seed 1, 1440 ticks, net on) logs **zero** `died (starved)`; stub run same seed → survivors ≥15. G5M6.sh carries the same zero leg.
- Best vs zero: **floor 1–2 starved** across ~200 GOAL-faithful configs on both paths (scripted-400 min 1; live-1440 min 1 with the fish errand). Attempt 1's best: starved=2 (Isla t624, Rosa t999), survivors 15. Zero was reached (24/24, item check verbatim rc 0) **only** by a net that corrects well-fed choices — out of bounds.
- Every other G5M6 leg is green: prompt 8 words, net-off starves (20 lines), compare prints the setting, stub floor 18 ≥15. M6 is blocked by this one leg.

## What was observed
1. The zero plateau exists only outside the GOAL boundary: FARM_CAP 104–118 × PREV_D 6–8 → live-1440 zero 24/24; that build is verify-RED on 4 pinned boundary tests (TestPlanSurface — t1 hunger-20 idle corrected to "homeward with food"; TestFastFakeShare — share 66% ≤70%; plus two source/panel pins) which hold "No rule corrects its choice, except the safety net [sends a starving villager to food]". (NOTES 2026-12-23; wiki Model client and fallback §M6b rung 2.)
2. Faithful net (correct only hunger ≥70; test-safe sub-lines preventive ≥40, bank ≥30) floors at 1–2 starved over ~200 configs sweeping nine knobs (ranges in wiki §M6b rung 2). Scripted-400: 96-config grid, min 1, no zero. (same)
3. The world is food-short by design: regrow cap ≈80 food/day vs ≈96/day demand at pop 20; +1 berry/bush/36 ticks vs ~20 mouths; balance is goal 6's non-goal. (NOTES; Careless model starvation wiki.)
4. Straggler traces: last deaths are remote forayers (42,57 / 44,34) looping gather-errand→idle on stripped bushes with stock 0; attempt-1 deaths at food 0/2; water sits by the death sites (fish errand took the floor to 1). (NOTES 257, 265.)
5. The world starves without any model: stub seed-1 1440 ends 18 alive, Tomas/Rosa starved with 23/27 food in store; net-off fixture: 20 starved. (NOTES 199, 258.)
6. No lever moves the floor: attempt 1 ruled out ID%2/ID%6 farmer groups (5/4 starved), regroup-home (survivors 11), slack cap (5/8), thresholds ≥30/≥20 (2), energy gate, fishing, retarget cap; rung 2 re-ruled out deeper farmer cap, auto-deposits ≥22–40 (2–3), camping (2–3). (NOTES 257, 266.)
7. The scripted/live "divergence" was a test artifact (missing ModelBacked marker); with it both paths agree — the floor is real, not a harness effect. (NOTES 266.)

## Causes
- **Check premise false under the GOAL boundary** (zero requires correcting well-fed choices). For: obs 1, 2. Against: nothing measured — the only zero ever seen came from the disallowed net class. Untested: the lead's keep/rewrite/drop ruling (item is [disputed]).
- **Food-economy shortfall** (~80 < ~96/day). For: obs 3, 4. Against: obs 1 — zero is reachable in the same economy; the stub loses 2 with 23–27 in store. Untested: goal-6 balance (non-goal).
- **Net's action window too narrow** (only ≥70; stragglers past rescue once bushes stripped, stock 0). For: obs 4. Against: obs 2 — test-safe widening (≥40/≥30) left the floor 1–2. Untested: crossing the boundary; engine-side food delivery (untried).
- **Tuning not sufficient** — tested and removed: ~200 configs plus attempt 1's levers never broke 1. Not the main cause.

## Tried
- Attempt 1 (aborted; nothing committed): preventive forage (carry==0, hunger≥40, berry ≤10) + ID%3 farmers + hoisted deposits + uncapped crisis errand → starved 2, survivors 15; alone. Variants, each alone: worse (obs 6) or no change (thresholds, energy gate, fishing, retarget cap).
- Rung 1 (flag only): off leg green (20 starved); on/off same world; alone, committed.
- Rung 2 full net per the handoff config: zero plateau 24/24 live, check rc 0 — but verify RED on the 4 boundary tests; faithful variant → floor 1–2; + fish errand → floor 1. No commit; tree restored. Never tried: faithful net re-run against TestFastFakeShare (not re-run since), engine-side delivery, rewritten zero leg.

## What the failures have in common
Every run — both sessions, both paths, every lever — passed the net-off, prompt, compare and stub-floor legs and failed only the net-on zero leg, same signature: 1–2 named stragglers dying at remote tiles on stripped bushes with stock 0 (food 0–2 at death); the only observed zero came from a net that corrects a t1 hunger-20 choice and breaks the GOAL boundary tests. No run failed on a crash, harness artifact, or other leg.

## Next
Best-supported cause: **the zero leg's premise is false for a GOAL-correct product** (subsumes economy/window causes; tuning refuted). It explains the commonality: same leg, same stragglers, zero only out of bounds.
Cheapest experiment to prove it wrong: build the floor-1 faithful config (fish errand, PREV_H=BANK_H=999, FISH=24), run the net-on leg once, dump the dying villager's state at the correction tick (nearest-bush berries, stock, distance, path). Food reachable at correction and the villager still died → in-boundary execution is the cause; start there. Food unreachable (as every trace so far shows) → premise-false stands; the item goes to the lead for the keep/rewrite/drop ruling (DIRECTION already teed the rewrite: net-off starves, net-on survives, stub ≥15), not more tuning. Not the economy cause: GOAL's non-goal (goal 6), and obs 1 shows zero is reachable in the same economy — the boundary, not the supply, binds.