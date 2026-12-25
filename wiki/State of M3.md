# State of M3

M3 = GOAL outcome 2 (`checks/G6M3.sh`). 2026-12-24: M3a [x] (do not re-open); M3b failed ×3 — two timeouts (patches 080919/092032), attempt-2 green on check, RED on M4's give golden → "M3b alone cannot hold M4's golden while the order runs"; M3-pre: combination as one set, m1dump first. M4-M7 wait. No goal-6 HINTS.md; archive M3 hits = goal-1-4.

## Target and today
- Target: `sweep --seeds 1-10 --ticks 4320` defaults → starved-with-food-in-store column 0 (hunger>90 deaths, Food+Fish>0; engine.go:136). Today **20** FAIL (G6M3.txt post-M3a); never lower.
- M4 upstream (≥8/10 zero-starved): seed-1 16/20 alive, 4 starved (baseline 17, 3; NOTES:394).

## What was observed
1. food5000 (shortage removed): 12 starved, surv 7 (State of M5).
2. M3b attempt-2 raw order: 5 dead, hunger exposure 7× base (25k vs 3.8k hot-ticks), stock 20→6, store once **78** (NOTES:401) — deaths despite stocked store.
3. Death dump: Tomas d7 asleep h100 stock 23 bush 1 tile; Rosa/Hugo stripped bushes stock 23/14; d16-19: 4 starved w/ food 14-16 (§16th; §M1e).
4. Meal ledger: 2361 eats — 1582 carry, 94 storehouse; 18% of gathers hit empty bushes (§M1e).
5. First deaths-0 shape: order+errand-peek+half-cap+forage-local-24 → starvation leg green, give 0/10000 (overlap 0 of 4146×19 carrier×hungry); meal-first/stargate/band>90/health-drop/stock40 shuffle 1-2, never 0 (NOTES:401).
6. M3a errand+wake: surv 17→16, stock 27→20, deaths earlier (7,8,19→5,14,15,18); variants all ≤16 (NOTES:390/394).
7. Hand trade (16 sess): delivery levers collapse chain/surv — sustain-ungate surv16-17; banking surv17 house1→0; shape-4 surv11; hut #2 stalled; lake 15/canal 13; fast-build house3@9 starves 8 (State of M1).

## Causes
- Margin delivery failure (dying never walk to the stocked store): for 1-4; against M3a errand alone → stock↓ deaths↑ col 20; untested: errand widened + walkers re-decide + rebalance as one set (M3-pre).
- Zero-slack hand economy: for 2, 7 (naming pulled hands off bushes, food 20→0 d9); against fast-build house3@9 errands flow (8 deaths = spiral); untested: +protection, order+rebalance.
- Ledger break-even (~80-90/d vs ~96/d @pop20; 16 sess + S1/S2 never lifted max(Food+Fish) >27 w/ surv≥20, §eighth/14th): against food5000 starves 12, store-once-78 deaths, column counts deaths WITH food; untested: GOAL-L37 rebalance (stock40 alone shuffled 1-2; eat_relief pinned).
- Carry-first meals: for 3-4 (94/2361 storehouse; 18% empty gathers); against 3b banked surv17, ledger ~6/d short; fish-first-at-90 → surv 0 (NOTES:269); untested: suppression under M3a+rebalance.
- Night-sleep pin: removal-tested (M3a wake) → worse; not main. Untested: wake+rebalance.
- Geography (shore 16-30 tiles): commute caps fish 6-8/fisher/d ~70% walking; #2 legal (279 sites) unfundable; untested: completing #2.
- Walker-skip (hunger-100 walkers never re-decide): Bea t341 beside a 7-berry bush (Load-test knobs); walker-ask kills rain>dry (121→0), mid-walk invalidation fails TestM4FullMilestone; untested under M3a (errand-peek, obs 5).
- Not M3's binder: ask economy (berry cap, §5th); birth gates (food5000 births 0; M5's).

## Tried
- M3a errand+wake (+variants ≤16): tests green, brainless 8/10 die. Alone.
- M3b full+split: two timeouts, patches saved. Attempt-2 (mined): check green, give golden red, order alone 5 dead, +errand-peek/half-cap/forage-local deaths 0, 5 levers shuffle 1-2. Combined; not landable alone.
- Sustain un-gate (±Food≥12): house0 fish0 surv16-17 — kills chain. Alone.
- Banking 3b: fish 3.3×, surv17 — ledger ~6/d short, food0@d21; +walk-target surv14.
- Hut chain: funds (fish13@d4) but #2 never completes; full chain surv13. Together.
- Lake/canal/plots: surv15/13/15-17, net-neg, broke goldens. Alone each / +routing.
- Berry walk-target: neutral alone; w/ banking surv14; broke house chain.
- Fisher errand 15; shore-locked/eat-order no-op; bank-gate widen (≥4, suppress<85) 5-7 deaths. Alone each.
- Meeting ungated 15 vs 17, gated identical; birth gates forced → 4 births (proof only), food-only → 0.
- M2b sweep+S1/S2: food/pop 1.5, ff33/surv17/births0; no entry.
- M6b net + ~200 cfg: floor 1-2 starved; net-on 17/net-off 20 — starving-only net cannot fix economy (NOTES:265/269).

## What the failures have in common
Every failed run ends: column >0 (20 today); deaths are margin cases — food in store at death (14-27; Tomas 23 + bush 1 tile; food5000: 5000; attempt-2: store once 78, collapse 20→6); store eaten 94/2361; stock ceiling 27, crash 0-6. Delivery/food changes pull the same forage hands (surv 11-16) or relocate deaths (M3a earlier, banking later); forage-protect changes leave break-even. Removing any one binder — shortage, night pin, routing — relocates, not clears. The one deaths-0 shape needed errand coverage and still broke the give golden — the give window sits between the starvation and fed walls; no lever lands alone. Chaos blocks single-edit convergence (gate 2v4 → surv 17v10; every change lands at/below baseline, reverted: 16 sess, M3a variants, attempt-2's 5 levers, ~200 cfgs).

## Next
Most-supported: margin delivery failure inside the carry-first hand economy — the dying never walk to the stocked store (errand band 70<h≤90 idle-only; night-wake h>90; walkers frozen); every widening trades forage hands at zero slack. Explains commonality: deaths are margin cases with food in store; delivery fixes relocated; food5000/store-78 rule out quantity; the only deaths-0 clear came from errand-coverage. Cheapest disproof: `go run ./tools/m1dump S 4320` seeds 1-10 (~11s/seed, no code change), pre-edit: predicts all deaths show dying NOT walking to the stocked store (errand un-fired, or stripped bush beyond reach-32) → delivery is the binder, M3-pre attacks it; if deaths instead show routed-to-store dying on the walk or eating store food then dying, the binder is walk budget/ledger — M4's rebalance lands with it.