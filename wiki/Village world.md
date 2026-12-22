# Village world

Goal-4 M1a "walking skeleton" (2026-12-21): the stock world becomes a village
world. Related: [[Checks yardstick]], [[Terrain generation]], [[Spawn night sleep]],
[[Save and load]], [[Load-test knobs]], [[Walking skeleton]] (goal-2's thinnest path).

Older entries: [[Village world archive]] (grep it for a detail, do not read it whole).

## M1 sixteenth session — the death dump ran; the ledger measured end-to-end; the commute tax confirmed from the fisher side (2026-12-22)

The consultant's next-experiment dump ran (`tools/m1dump`, new): at each starved
death it prints hunger/health/carry/sleeping/job, the storehouse stock, the
nearest bush-with-berries and its distance, the nearest water, and the last
decisions. Branch-1 confirmed from the sleep side and from the walk side:

- **verified** (our build, dump): Tomas (day 7) died **sleeping** — hunger 100,
  health 0, storehouse food 23, a berry bush with 2 berries one tile away; his
  last acts were empty gathers and "seeking food" walks. Rosa (day 8) and Hugo
  (day 19) died awake, bouncing between distant/empty bushes (3,55 / 35,60 /
  19,5) while the storehouse held 23/23/14. The geography: the SE water sits
  inside the forage zone (`tools/m1map`: water at y 42-59, bushes y 42-59,
  storehouse (29,28) — the shore is 6-9 tiles from the death sites, 20-30 from
  the storehouse).
- **verified** (our build, `oe run --seed 1 --ticks 4320`, tree reverted after):
  six shapes measured on seed-1, all at or below the 17-survivor baseline:
  (1) wake-at-hunger-90 + construction-take materials-only + fish-sustain
  un-gated: 15 surv — fish flows (fi ≤154/day) but the forage hands collapse
  (gather 100→43) and Ana exhausts (sustain had no energy gate);
  (2) job-gated + energy-gated sustain, deposit hold 6: 16 surv — fish banks
  8-16 early then is eaten as food→0;
  (3) hold 10 + the room-gate fix (a full-hold fisher is the carry cap; the +1
  room gate locked it out of the storehouse — `routeJob` broke on `!room`
  before the deposit branch) + adjacent-deposit (the bank walk eats on the
  way, so the deposit must not re-gate on the hold): fish banks 6, deposits
  1-5/day, day-14 mass die-off (4 deaths with food 13 in the storehouse);
  (4) hold 4: fish 16-20 banked, **house 2 by day 28** (wood errands flow once
  the take-fix holds the buffer), 15 surv — the per-day ledger
  (`tools/m1ledger`): berry deposits +2-6/day, fish deposits ~5/day average,
  Food+Fish peaks 36 < the 40 birth gate;
  (5) scarce band two sixths fisher (jobForNeed case 2): 13 surv — deposits do
  NOT scale with fisher count: the commute (20-30 tiles each way) caps catch at
  ~6-8/fisher/day, under the fisher meal budget (4.8) + forage interruptions;
  more fishers eat the catch they haven't banked.
- **verified** (our build, `tools/m1carry`): fishers reach CarryFish=10
  (Rosa/Eero/Remy) — the hold fills; the bank walk and the eat-own-catch
  routine are where the catch is lost, not the shore.
- **theory** (derivation, re-confirmed): with the shore 20-30 tiles from the
  storehouse, no-hut fish throughput is commute-capped and the ledger cannot
  reach the 40 birth gate; the hut chain (storehouse#2 + hut, §fourteenth's
  279 legal #2 sites / 4 hut sites) remains the only derived path, and it is
  unfundable in the stub (no propose phase for #2, wood-gated errands).
  Not a false premise — the work, over one session, for the sixteenth time.
- Tools kept: `tools/m1dump`, `tools/m1map`, `tools/m1ledger`, `tools/m1fish`,
  `tools/m1carry` (TOOLS.md). The red-first 4-leg test
  (`cmd/openemergence/m1_sustain_test.go`, seed-1 4320: starved 0, houses ≥3,
  popMax ≥25, survivors ≥25) was removed with the revert — recreate it verbatim
  when the fix lands (NOTES 2026-12-22, sixteenth session).

## M2b's chain-entry experiment fires (b): no entry on the current tree (2026-12-22, M2b session)

HINTS §M2b(2) named the smallest experiment that decides whether M1's chain
(storehouse #2 → errand funding → hut → fisher banking) has an entry. Ran it on
a /tmp copy (`/tmp/opencode/m2bchain`, knobs off byte-identical to the real
tree: parity `state: a8029c0ea6b8ce20` on seed-1 4320): `OE_PHASE2` (phase
order offers storehouse #2 right after house-1, engine.go:1397 case),
`OE_ERRAND` (wood-errand buffer bypass from day ≥5 for `nameHash%6==0`,
plan.go:233), `OE_BANK3B` (fish-carrier eat-suppression engine.go:390, deposit
gate `CarryFish>=1 && Hunger<90` llm.go:1034/plan.go:438, fisher sustain
un-gated engine.go:438), `OE_SURPLUS_K` (surplus line multiplier, engine.go:381).

- **verified** (our build, seed-1 4320, full chain PHASE2+ERRAND+BANK3B+
  SURPLUS_K=1.5): survivors 13, 7 starved deaths, wood 0 for the whole run,
  storehouse #2's site never opens (`open_sites` 0 from day 17), `stock.fish`
  never leaves 0, max food 29 (food/pop 1.53). Mechanism: `buildReady`
  (plan.go:346) needs 15 wood/6 stone in the village before #2's site proposes;
  the bypassed errand hands gate `Hunger < 70`, and the food crash to 0 on
  house-1's completion day (16-17) never opens it — the zero-slack derivation
  (§fourteenth) holds.
- **verified** (our build): PHASE2+ERRAND alone — surv 17, house day 19 (the
  ratchet barely holds), #2 never completes, fish 0. BANK3B+SURPLUS_K=1.5
  alone — surv 13, fish 0: the sweep's fish-7 banking shape does not
  reproduce; the 16-tile commute eats the catch before the 70-90 suppression
  window closes.
- **theory** (HINTS §M2b(2) verdict (b)): the chain has no entry on the current
  tree; M2b's plentiful leg (food/pop > 5) needs M1's banked-fish economy, M1
  is the blocked `- [!]` item, and DIRECTION parks M2b/M5b behind M1. The loop
  keeps assigning M2b whose check cannot pass before M1 lands — the lead's
  item-vs-check judgment is needed (block M2b behind M1 in PLAN, or amend
  GOAL). A check-weakening rewrite stays barred (QA false-close precedent,
  NOTES 2026-12-22).
- **verified** (2026-12-22 follow-up session, commands run): the restoration is the
  tree's latest commit on `checks/G4M2.sh` (d81cfdf, intact); `sh checks/G4M2.sh` →
  5 landed legs PASS + designed `FAIL: no day with food/pop > 5 … max food/pop 1.5`
  rc 1; `./verify.sh` rc 0 (`verify: OK`). The re-assigned item's named defect does
  not exist — premise false; no product change, check-weakening rewrite still barred.
- **verified** (2026-12-22 M5b session, commands run): the M5b restoration is the
  tree's latest commit on `checks/G4M5.sh` (b076d5f, intact — leg 4 demands a day
  row `births > 0` + the feed `have a child`; CHECKS.md M5 bullet updated);
  `sh checks/G4M5.sh` → three landed legs PASS + the designed `FAIL: no day row
  carries births > 0 … max births/day 0` rc 1; `./verify.sh` rc 0. The named defect
  (the script still retiring the legs) does not exist — premise false; the check's
  red is M1's red by design (cause-removal: both gates forced open → births 4; the
  score gate survives food-gate removal — HINTS §M5b(1)). The lead should block M5b
  behind M1 (same item-vs-check judgment as M2b, blocked e83ab11).

## M1 re-filed session — shape-(4) reconstruction: the sustain un-gate is the lever, and the Food≥12 gate does not preserve the house chain (2026-12-22)

All numbers **verified** (our build, /tmp copies, seed-1 4320; scripts /tmp/opencode/sweep2.py):

- **verified**: take-materials-only alone, +hold4, +roomfix, +(3b) engine suppress — each bit-identical to baseline (`state: a8029c0ea6b8ce20`, surv 17). The suppress never fires standalone: fishers hold no CarryFish>0 at hunger>70 (eat-own-catch takes the catch first), so without the sustain un-gate banking never starts.
- **verified**: any fisher sustain un-gate (Food≥12&&Energy≥20, food≥12, energy≥20, fisher-only) with suppress → house 0, fish 0, surv 16-17 — the un-gate kills the house chain (§fifteenth's E1 finding), and **the §15 `Food ≥ 12` gate does NOT preserve it**: food stays ≥12 through the house-1 phase, so the gate never returns fishers to forage while the chain is up. The item's untried lever measures dead as a chain-preserver.
- **verified**: the one banking reconstruction that banks (take-fix + G1 gate + hold4 + roomfix + adjacent-deposit, no suppress): surv 11 (`981ada4eace68fb8`), fish 20, **Food+Fish peaks 40 = the birth gate** — the ledger arithmetic closes — but house lands day 24 (breaks the day-20 ratchet) and surv 11 < 16 floor. Not landable; the shape-(4) recorded numbers (surv 15, house 2 by day 28) do not reproduce on the committed tree (chaos sensitivity, §fifteenth).
- **theory**: the sustain un-gate trades the house chain for the ledger (hands leave the errands); no reconstructable shape keeps house-1 ≤ day 20 AND banks fish. The four legs stay one closed loop.
- TDD test `internal/llm/m1_sustain_test.go` (four legs) recreated red-first ("3 starved / 1 house / pop 20 / surv 17") and removed before commit (LESSONS); verbatim in NOTES.md 2026-12-22 M1-re-filed session.

## M1 re-filed session 2 — the knob space swept to its ceiling; the hut chain funds under sustain-4 and stalls at the builder/food side (2026-12-22)

The re-filed item's sweep discipline run to exhaustion on the committed tree
(defaults bit-identical: `state: a8029c0ea6b8ce20`, surv 17).

- **verified** (our build, `tools/m1sweep` sweep 1, 120 shapes on seed 1):
  with the free ledger numbers in one struct (`internal/sim/economy.go`,
  `OE_*` overrides — sustain mode {surplus, no-site, Food≥12, both, always}
  × fisher-only × hold {2,4,6} × bank hunger {65,80} × eat-suppression +
  roomfix/adjdep/takemat), the ceiling is **ff 33 / surv 17 / births 0**; the
  best legs1 shape (`sustain4 sustf0 hold2 bankh80 suppress1`) raises
  **house 3@day 9** but starves 8 (surv 12, births 0). No shape passes the
  four legs — the sustain-gating + banking space is exhausted.
- **verified** (our build, hut chain built: `OE_HUT` phase cases +
  `OE_SHORE` `firstBuildTileShore`, sweep 2 = 288 runs): the chain is
  mechanically alive and **funds itself under sustain-4** — fish 13 banked by
  day 4 (suppress banking works), wood errand chops 4→14 by day 17 (the
  §fourteenth wood wall does not hold under sustain-4), **#2's site opens
  ~day 18** (15 wood/8 stone ready) — but **#2 never completes** (sites 1
  through day 29): the site stalls at food 0, the banked fish having fed the
  crash; no fed builder. The funding wall moved from wood to the
  builder/food side.
- **verified** (our build): talks fire on meetings (decide: adjacent + not
  hungry → talk, +5 both; `meetingWorth` asks strangers once/day) — the
  evening-walk meeting rule plus a ≥40 ledger would carry births; the blocker
  is the ledger holding ≥40 for ~10 days, which no measured shape reaches
  (best ff 33; the §sixteenth-session shape-(4) peak of 40 does not
  reproduce on this tree).
- **ruled out** (measured, this session): no knob shape in the sustain-gating
  × banking × hut-chain space passes the four legs on seed 1; the fast-build
  (house 3@day 9) shape's food protection and the #2 stall's builder/food
  gate are the two untried halves of the closed loop (NOTES 2026-12-22).
- The red-first four-leg test was recreated (seen red: "3 starved / 1 house /
  pop 20 / surv 17"), removed before commit (LESSONS); verbatim in NOTES.md.
