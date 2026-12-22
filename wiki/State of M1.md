# State of M1

## Target and today
`sh checks/G4M1.sh` — **T2 rewrite (2026-12-22, verified)**: seed-1 `run --ticks 4320` (stub,30d) runs to the end with ≥15/20 alive, ≥1 house, every death carrying its cause, metrics columns unchanged, +TestVillageWorld; green on the committed tree (rc 0: surv 17, house 1, deaths `starved`; negative control: survivors leg at 18 fails rc 1). The old strict legs (nobody starved, ≥3 houses, pop≥25) are superseded by TICKETS T2, not withdrawn by a reachability ruling. Old strict record: rc1 `FAIL starved Tomas/Rosa/Hugo`; unit+metrics PASS. surv17(`a8029c0e`), house1(d19-20), pop20, births0, food27(<40), food/pop1.5. Best: no-starve never (best 8 starved); houses≥3 once (fast-build 3@9, 8 starved/surv12); pop≥25 never (both gates→4 births→pop still <25); surv≥25 never (best18 lucky). M2b/M5b `- [!]` retired by the goal change.

## What was observed
1. Break-even, leak0 (§8): prod ~80/d vs demand ~96/d @pop20 (4.8 meals/d); no edit lifts max(Food+Fish)>27 w/surv≥20 (§7/8: legs one loop). Stock 20-27, crashes 0-6 at house-1. Structural; food levers pulling hands off bushes worsen.
2. Death w/food in storehouse — hunger spiral (§16;§M1e): Tomas d7 died sleeping, hunger100, food23, bush w/2 berries 1 tile; Rosa/Hugo at empty bushes, stock23/14; d16-19: 4 starved w/food14-16. 94/2361 meals from storehouse (1582 carry) — "food exists; dying can't reach it."
3. Fish (only uncapped,L26) eaten in place/commute-lost: fish0, CarryFish0 (own-catch; bank gate no-op). (3b) probe (§13): fish115→381/30d,53 dep,surv17 — but ledger ~6/d short (90v96), food0@d21; ~70% ticks walking,~5 fish/fisher/d. Deposits don't scale w/fishers (2/6:surv13) — commute caps ~6-8/fisher/d.
4. Banking trades chain for ledger (§15): suppress+bankwalk+sustain-ungate fish17@d26 but houses1→0,surv16 — bankwalk eats storehouse food, stockFoodAt≥12 locks stone errand, propose0v2. Food≥12 gate doesn't preserve chain. Best: surv11,fish20,Food+Fish40=gate — house d24, surv11<16.
5. Hut chain funds under sustain-4,stalls builder/food (refiled2): fish13@d4,wood→14@d17,#2 site~d18 — #2 never completes (food0,no fed builder). Chain-entry(b): surv13,wood0,#2 never opens,fish0 — buildReady needs15w/6s; Hunger<70 errand never opens thru crash.

## Causes
- Ledger break-even (~90v~96): for leak0,stock≤29<40,food/pop1.5; against not sole (food5000 starves12/births0, food-gate-only→0); untested sustained≥40+meetings→births.
- Routing/hunger spiral: for dump (food23+bush1tile,died sleeping), carry-less hunger→berries only (llm211), sleep holds; against pantry-rescue walks collapse (surv12-15); untested hunger exception to night sleep (never tried; goal-3-pinned).
- Eat-own-catch+commute caps fish: for fish0, bank gate no-op, (3b) ~70% walking ~5/fisher/d; against fishers don't die on bankwalk (surv17=base), hut banks13@d4; untested fisher camping at hut.
- Zero-slack hand economy: for food crash at house-1, wood max10=start, naming collapses berries (surv13), sustain-ungate kills chain; against sustain-4 wood→14 #2~d18, fast-build house3@9; untested fast-build food protection.
- Birth score gate (co-binder): for removal (food-only→0,both→4), residents15/50, talks need fed adjacency+metToday; against GOAL-pinned, not sole (food5000 starves12); untested score-only isolation.
- Geography (shore far): for Manhattan17>12, lake/canal neg; against chained #2 legal+fuels under sustain-4 (not a wall); untested completing #2.
- Tending ceiling: for field-doubling crops~13.5 berries→60 surv16, farmer1/3 supply=base, plots never tended; against field~16-17 ceiling, asks unsaturated; untested none (plots dead 4 ways).
- "Pop25 unreachable" (withdrawn): for 16 sess≤base, 96<120; against lead withdrew, derivation misses GOAL-uncapped fish/huts/plots, shape-4 hit40. Measurement, not derivation.

## Tried
(no-op=bit-identical a8029c0e.)
- Berry walk-target: neutral alone,neg w/banking (surv14,-16/d); broke chain 1 shape.
- Bankwalk alone(3b): fish3.3x,53 dep,surv17,ledger~6/d short,food0@d21 — not enough alone; +walktarget/suppress worse,gate≥1 optimal.
- Chain phase-order no-op (wood food-gated); full chain worse (surv13,#2 never opens) — entry(b). Hut under sustain-4 funds (fish13,wood→14,#2~d18) but #2 never completes.
- Sustain-ungate: house0,fish0,surv16-17 (Food≥12 doesn't preserve); ungated sustain surv12-13; E1 fish17/houses1→0; shape-4 Food+Fish40/house d24/surv11.
- Pantry-rescue catastrophe (surv12); hunger gate85 collapse (surv10-12); stockFoodAt6 worse; farmer1/3 no gain; hungry storehouse walk/day-1 errand/headroom<45/farmer residue worse; buffer8 no-op.
- Plot-first/+stone/day-2/plot-take/no-ride/errand-relax: worse/no house (surv15-17) — chicken-egg → decoupling e06c719 (surv16→17,red). Centre/50-50/truncation/hunger-budget/tighter-gates worse.
- Lake (surv15)/canal+routing (surv13) worse; fisher bankgate≤10/eat-order/shore-locked no-op; hungry fisher errand worse (surv15). Latent: e7b15df sustain, 483049f meeting (ungated regress), 2d1354c take gate (byte-id); house repair d19-20.
- Sweeps: M2b food/pop1.5=base; S1(120) ff33/surv17/births0 (house3@9 starves8); S2(288) same — none pass 4; 13 other routings worse/no-op (surv7-16; names in dead-map).

## What the failures have in common
Every run: births0, houses≤1-2, 3+ starving w/food in storehouse, stock never≥40. Throughput levers pull forage hands (collapse chain/surv); forage-protecting levers leave ledger break-even + births0 — score gate rides same hunger-gated meetings (fed adjacency,10/daily/pair) as ledger+chain. Chaos (§15: gate2v4→fish17v2) blocks single-edit convergence.

## Next
Most-supported (cause-removal) is the birth score gate (food-only→0,both→4) — explains only births, not starvation/hand-trade. Cause of the commonality: hunger-bound hand economy — ledger/houses/meetings/births ride same forage hands+hunger gates, each lever trades one leg. Not score gate: GOAL-pinned, lever latent+regresses ungated (17→15), food5000 starves12/births0. Cheapest falsifier: fast-build (house3@9) w/ food protection not pulling forage hands (its 8 deaths = §16 spiral); if starvation clears w/o houses collapsing, loop falsified, else holds. Cheapest untried (refiled2 next(c)).