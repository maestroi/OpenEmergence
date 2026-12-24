# State of M5

M5 = "children are born" (ACCEPTANCE M5; GOAL "Families and births"). Live item `- [!] M5b`: restore G4M5.sh's run-level births legs (landed b076d5f; red by design until M1). Waiting on it: DONE (waits M1/M2b/M5b) and the REGRESSION re-queue `regression [M5 children are born]` (e83ab11→b076d5f, deleted twice as false-premise). TICKETS T2 (2026-12-22) supersedes the run births clause.

**T2 supersession landed (2026-12-22, (T2) G4M2/G4M5 rewrite):** `checks/G4M5.sh` dropped the run-level `births > 0` / `have a child` legs; the births proof is the prepared-village couple test `TestBirths` (couple ≥50 both ways + house bed + ≥2 food/villager → child + the `have a child` feed line — the test already carries the feed-line assertion, so no Go source changed). **verified** (our build): `sh checks/G4M5.sh` rc 0 — child rows (Bea), TestBirths+TestStubChildNeverWork gates, death line / no old age / cap 60 (max 20, surv 17); negative control — cap leg tightened to ≤19 → `FAIL: population passed the 60 cap: 20` rc 1. The M5b economy work below stays parked measurement for the next goal; the run-level red it chased is no longer a check.

## Target and today
- Run legs: a day row births > 0 + feed `have a child` on seed-1 4320. Committed tree: 0 / never (10 re-confirmations: surv 16-17, births 0). Scratch best: 4 (both gates forced). pop ≥25 via births: never (best 20; 18 with rules broken).
- Lifecycle legs: all green — TestBirths pins every number, TestStubChildNeverWork, child rows rc 0, no old age, cap 60 (max 20), death line `Tomas: died (starved)`. Red is run-level.
- **Stale (2026-12-24, T4 guard)**: the death line is the old ask-driven world's. T3a's thriving defaults (jobs engine) made seed-1 @4320 death-free — `survivors: 47`, 0 deaths, state `95b033ea25bfe45d` (our build; reference: docs/GOAL-6-SIMULATION-REVIEW.md §1 "Deaths in all 20 villages 84 → 1", GOAL 6 "the village feeds itself"). Measured: pre-T3a (b111009) `Pia/Luna: died (starved)`; at the T4 fix's base (0c8de3c) the same 0 deaths and the same G4M5 FAIL — so `checks/G4M5.sh`'s death leg has been red since T3a, not broken by T4. Re-recording/retiring that assertion is M9's (T3 item 5: old-way-of-choosing promises are replaced by this goal's outcomes). **verified** (our build + the review's table).

## What was observed
1. Both gates forced open (BirthScoreMin 50→0, BirthFoodPerVillager 2→0) on the stock ledger → births 4 (days 20/23/26/29 = the 3-day cooldown), have-a-child ×4, surv 17: the gates are the binder (house-1 day 19-20; beds exist ~10 days). (m5bprobe2; HINTS §M5b(1))
2. Food gate open only + meeting walk ungated → births 0, maxrel 5; with storehouse 5000, house-1 adults scatter, top mutual 5, 12 starve (surv 7) — the score gate survives food-gate removal. (m5bprobe; HINTS §M5b(1); confounded)
3. Score ceiling: house-1 residents top out 15/50 mutual (Kiran↔Bea 5/15, one −10 theft), village-wide 25 (Tomas↔Juno); 75 talks/30d; 50 needs 10 mutual talks (+5); metToday = one meeting ask/pair/day; talks only well-fed + adjacent. (archive §two birth blockers)
4. Berry 4× (BushRegrowEvery 36→9): surv 14, births 0, maxfood 25 < 28 — surplus does not bank; the talk barrier stands. (NOTES-archive A)
5. Birth rules broken (score 5, food gate 0): births 4, pop 18 < 25 — even broken GOAL rules miss the pop leg; the economy must move too. (NOTES-archive B)

## Causes
- Ledger break-even / food gate (stock ceiling 27 < 40): for — leak 0; stock 20→27 then crashes 0-6 at house-1. Against — food-gate-only → births 0; food 5000 → births 0; both-open → 4 on the stock ledger. Untested — sustained ≥40 ~10 days with meetings firing (best ff 33).
- Score/meeting gate (decisive co-binder): for — food-only → 0 maxrel 5; residents 15/50; metToday once/day. Against — GOAL-pinned L48; ungated meeting rule regresses 17→15; never shown to bind alone. Untested — score-only isolation (missing quadrant).
- Hunger-bound hand economy: for — every bank/shore/sustain/errand/plot lever collapses chain or surv (ungated sustain 12-13; pantry 12-15; fisher errand 15; plots net-neg; fast-build starves 8). Against — food is not the sole births binder (obs 2). Untested — fast-build (house 3@day 9) with food protection that does not pull forage hands.
- Geography (shore 16-20 tiles; water Manhattan 17 > 12): for — no-hut fisher commute-capped 6-8/day; lake/canal net-negative. Against — chained #2 sites legal (279), funded under sustain-4 (fish 13@d4). Untested — completing #2 (never: food 0, no fed builder).

## Tried
- G4M5.sh legs restored (b076d5f): landed; red by design; falsified on synthetic inputs.
- Both gates forced (scratch): births 4 — proof only; GOAL-pinned.
- Food gate only + ungated walk: births 0 — not enough.
- Meeting rule: ungated surv 15 vs 17 — worse; gated bit-identical — latent.
- Berry 4×: births 0, surv 14 — breaks L27, does not bank.
- Birth rules broken: births 4, pop 18 — breaks L48, still misses.
- Cohabitation affinity: unchanged — not enough alone.
- Fisher self-feed/shore errand ×3: surv 13-15, fish ~3/day, Fish 0 — worse.
- Pantry errand: surv 12-15, stock 0@d1 — worse.
- StockCap 5→10: surv 15, ceiling 27 — no gain.
- Sustain un-gate (incl. Food≥12): house 0, fish 0, surv 16-17 — kills house chain.
- Hut chain under sustain-4: funds (fish 13@d4, #2~d18) but #2 never completes (food 0, no fed builder) — not enough alone; fed-builder combo untried.
- Banking reconstruction (take-fix+hold4+roomfix+adjdep): Food+Fish 40 = gate, house d24, surv 11 — not landable; +suppress/hold worse (surv 13-16).
- Sweeps S1/S2: ceiling ff33/births0 — knob space exhausted.
- Check-weakening: barred (QA false-close precedent).
- Loop M5b attempts ×2 (132107/134839): notes-only, premise false.

## What the failures have in common
Every run, incl. the ones that broke GOAL constants, ends: births 0, stock never ≥40 with the chain alive (max 27; the single 40 came with house d24/surv 11), houses ≤1-2, 3+ starving with food in the storehouse (Tomas d7: hunger 100, food 23, bush 1 tile; d16-19: 4 starved w/ food 14-16). The same triple holds: a starving village cannot bank (revolving door + eat-own-catch), cannot house (errands pull forage hands), cannot court (talks need fed adjacency, once/day/pair). Both birth gates ride the same hunger-gated hand economy as the ledger; chaos stops single-edit convergence.

## Next
Most-supported: the birth gates are the binder, the score gate decisive after food-gate removal (both→4; food-only→0) — explains births 0 everywhere but not the starvation/hand trade-off. The cause that explains the commonality: the hunger-bound hand economy — ledger, house chain, meetings and births draw on the same forage hands under hunger gates; every lever trades one leg. Cheapest falsifier: the untested score-only quadrant — BirthScoreMin→0, BirthFoodPerVillager kept 2, seed-1 4320, one scratch build + run; if births land, the food gate was not the binder and the score-decisive story is wrong, if 0 both gates bind and the hand economy stands upstream. Why not start there: every lever is measured dead across sixteen sessions, the knob space swept to its ceiling (ff33/births0); no cheap experiment discriminates it — the score-only probe is one build + one run deciding whether the gates story is right before the economy re-opens.