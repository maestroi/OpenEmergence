# State of M3

M3 = "no avoidable starvation" (ACCEPTANCE M3, GOAL outcome 2). M3a landed 2026-12-24 (check green, item open); M3b/M3 untouched; M4-M7 waiting. No goal-6 HINTS.md; NOTES-archive M3 hits are goal 1-4 ids, excluded.

## Target and today
- Target: `sweep --seeds 1-10 --ticks 4320` default rules → starved-with-food-in-store column 0 (hunger>90 deaths with Food+Fish>0, engine.go:136); per-seed starved_food=0. Check `sh checks/G6M3.sh`.
- Today: column 20 FAIL (G6M3.txt 2026-12-24, post-M3a; NOTES.md:393); never lower. Seed-1: 3 starved (baseline a8029c0e, food 23/23/14 in store) → 4 on M3a (d5,14,15,18).

## What was observed
1. food5000 (shortage removed): 12 starved, surv 7 — "routing cannot deliver food" (State of M1/M5; NOTES.md:45).
2. Death dump: Tomas d7 asleep, hunger 100, stock 23, bush 1 tile away; Rosa/Hugo on stripped bushes, stock 23/14; d16-19: 4 starved w/ food 14-16 — point-blank food deaths (Village world §16th).
3. Meal ledger: 2361 eats — 1582 carry, 94 storehouse; 18% of gathers hit empty bushes; stock 20→27→crash 0-6 at house-1 — store not eaten from (archive §M1e).
4. M3a (GOAL order + night wake): seed-1 surv 17→16, stock 27→20, deaths 7,8,19→5,14,15,18 — night-pin removed, target missed worse; variants (unclaimed/reach16/fish-shore/fish-last/wake-alone) all ≤16 (NOTES.md:390/394; Stub survival order).
5. Hand trade (16 sess): every delivery lever collapses chain/surv — sustain-ungate house0/fish0/surv16-17; banking surv16 house1→0; shape-4 surv11; pantry-rescue surv12-15; hut #2 never completes; canal 13; lake 15 (State of M1; archive §15th/16th).
6. Ledger break-even: supply ~90/d vs demand ~96/d @pop20; 16 sess + S1(120)/S2(288) never lifted max(Food+Fish) above 27 w/ surv≥20; M2b max food/pop 1.5 (archive §eighth/14th). Chaos: gate 2v4 → surv 17v10, shape-4 unreproducible (15→11) — single-edit runs can't rank shapes (archive §15th).

## Causes
- Delivery failure (dying can't reach food): for 1-3; vs M3a errand landed → stock↓ deaths↑ column 20; untested: errand band (70<h≤90 only; h>90 night-wake only; walkers never re-decide — Ask-budget pin), errand+M3b+M4, death-dump.
- Night-sleep pin: for Tomas asleep; vs M3a removed → worse. Removal-tested — not main. Untested: wake+rebalance.
- Ledger break-even: for 6; vs food5000 starves 12, column counts deaths WITH food in store; untested: M4 rebalanced default set (GOAL L37; never tried).
- Zero-slack hand economy: for 5 (bush gate load-bearing: Mira d8; naming shuffles 16th survivor, 9+ cfg 13-15); vs fast-build house3@day9 errands flow (8 deaths = spiral, protection untested); untested: fast-build+protection, M3b order.
- Carry-first meals: for 3; vs 3b banked surv17 but ledger ~6/d short; fish-first-at-90 → surv 0; untested: suppression under M3a+rebalance; fisher camping.
- Geography (shore 17-23 tiles): commute caps fish 6-8/fisher/d, ~70% walking; vs chained #2 legal (279 sites), lake/canal net-neg; untested: completing #2.
- Ask economy: superseded — e7b15df fisher 306/30d; bottleneck is berry cap, not asks (archive §5th).
- Walker-skip (hunger-100 walkers never re-decide): Bea died t341 beside a 7-berry bush (Load-test knobs); vs walker-ask and mid-walk invalidation both dead; untested: under M3a+GOAL L29 (M3a covered sleepers only).
- Birth gates (M5): food-only→0/both→4; not the binder; score-only quadrant untested.

## Tried
- M3a errand+wake (+variants ≤16): tests green, brainless 8/10 die. Alone.
- Sustain un-gate (±Food≥12): house0 fish0 surv16-17 — kills chain. Alone.
- Banking 3b: fish 3.3×, surv17 — ledger ~6/d short, food0@d21; +walk-target surv14.
- Hut chain: funds (fish13@d4) but #2 never completes. Alone; fed-builder untried.
- Full chain: surv13, 7 starved, #2 never opens. Together.
- Lake/canal: surv15/13, broke goldens. Alone / +routing.
- Plots ×3: surv15-17, net-neg. Alone each.
- Berry walk-target: neutral alone; w/ banking surv14; broke house chain.
- Fisher errand/camp/eat-order/bank-widen: surv15 / no-op / no-op / surv0.
- Meeting ungated: surv15 vs 17; gated bit-identical.
- Birth gates forced: births 4 (proof only); food gate only: 0.
- M2b sweep (27) + S1/S2: max food/pop 1.5, ff33/surv17/births0; no entry.
- M6b net + ~200 cfg: floor 1-2; rung-2 net-on 17/3-starved, net-off 20 — T2 floor.

## What the failures have in common
Every failed run ends the same: column >0 (20 today); deaths are margin cases — carried food out at a stripped bush/distance while the store holds food (14-27 at death; Tomas 23 + bush 1 tile; food5000: 12 starved with 5000 in store); store eaten from 94/2361 times; stock never buffered (ceiling 27, crash 0-6). Delivery/food changes pull the same forage hands (chain collapses, surv 11-16) or relocate deaths (earlier: M3a; later: banking; stragglers: nets); forage-protecting changes leave break-even and same deaths. Removing any one binder — shortage, night pin, routing — relocates rather than clears. Chaos blocks single-edit convergence: each change lands at or below baseline and is reverted — 16 sess, M3a variants, ~200 net configs.

## Next
Most-supported: margin delivery failure inside the carry-first hand economy — the dying never walk to the stocked store (errand only 70<h≤90 idle; h>90 night-wake only; walkers never re-decide), and every delivery widening trades forage hands at zero slack. Explains commonality: all 20 deaths are margin cases; every delivery fix relocated them; food5000 shows not quantity.
Cheapest disproof: `go run ./tools/m1dump S 4320` seeds 1-10 (no code change; ~11s/seed): each death's hunger/carry/sleeping, store food, distance to store/bush/water, decisions. Predicts all show dying NOT walking to the stocked store (errand un-fired, or stripped bush beyond reach-32). If instead they show routed-to-store dying on the walk or eating store food then dying, delivery is wrong — binder is walk budget or ledger (M4 rebalance).