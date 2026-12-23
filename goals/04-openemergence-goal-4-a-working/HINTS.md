# HINTS

## M1

### Round 3 (session 14, 2026-12-22) — the combination probe ran: result (b), worse; the chain derivation opens the geography

Baseline re-confirmed once: `sh checks/G4M1.sh` → FAIL Tomas/Rosa/Hugo starved
(TestVillageWorld + metrics-day-rows PASS). No external target exists (GOAL
L20-21: original game) — web/reference compare stays ruled out (round 1).

**Probe 1 — the round-2 verdict's combination, ran and failed.** /tmp copy
`/tmp/opencode/m1probe3`: (3b) diff verbatim (eat-suppression + bank-walk +
`CarryFish>=1 && Hunger<HealthHungerAt` + fisher sustain un-gated) PLUS
walk-targeting (view targets the fullest bush within 8 tiles instead of the
nearest gatherable one). Result: **survivors 14** (baseline 17, banking-only
17), food max 25, fish max 6, 6 starved (days 6-28, gradual), totals supply
74/day vs demand 82. Isolation run ((3b) alone, walk-target reverted):
survivors 17, food max 28, fish max 4 — reproduces round 2 exactly. So the
walk-target half is the negative: on the banking shape far-walks to "full"
bushes cost ~16/day of berry throughput (arrivals land on regrown-empty
bushes; the §sixth realization was already only 40/440 gathers ≈ 1.3/day, not
the +14.7 potential). **Round 2's 90+14.7=105 arithmetic is falsified by
measurement.** Result (b): food still declines → escalation branch.

**Probe 2 — the derived geography question (scratch test, engine's own rules).**
`buildDist` is MANHATTAN (village.go:297-317), `BuildStorehouseRange 12`.
Seed-1: storehouse (29,28), nearest water (29,11) → Manhattan 17 > 12 →
**0 legal direct shore-hut sites** (the §eleventh wall, confirmed as a
placement fact). BUT the chain is legal: **279 legal storehouse-#2 sites**
(≤12 Manhattan from #1, clear footprint), closest (28,15) = 4 Manhattan from
water; **4 legal hut sites** (e.g. (31,7), (32,7)) within Chebyshev 5 of water
and ≤12 Manhattan from #2. GOAL's placement rules admit a shore fishing route
via ONE intermediate storehouse — the geography is not walled. The dead-map
lake (§tenth) / canal (§eleventh) entries are WATER edits that cut the forage
zone; a shore-side storehouse site edits no terrain. Not on the dead map.

**Root cause, refined.** The ledger needs ≥24/day net banked fish at pop 25
(demand 120 − berries 80 − crops 16); fish is the only uncapped source (GOAL
L26). Round 2 named the binder "supply 90 vs demand 96 + the commute"; the
probes below derive WHY the commute cannot be removed and the chain that
would remove it cannot be funded — see "The derived close" after the probes.

**Probes 3-5 — the chain and the throughput variants, all measured.**
- **Chain phase-order probe** (storehouse #2 after house-1, then hut, shore-side
  `firstBuildTile`): **bit-identical run** (state 054d3b92). Cause: the wood
  errand is food-buffer-gated (`VillageFood+VillageFish >= stockFoodAt`,
  `plan.go:233`) and `buildReady` needs wood 15; max wood across the run is
  **10** (the start stock) — the village never chops beyond house-1's cost, so
  #2's site never opens. The zero-slack wall, measured again on a new shape.
- **Bank-gate variants** (stub gate `CarryFish>=4` + engine fallback `>=3`:
  5 deaths, fish max 0; decide-side bank suppression below hunger 85: 7 deaths,
  food max 22, supply 66/day): both worse than (3b) gate≥1. The ≥1 forced
  bank-walk is the local optimum of the routing family.
- Probe matrix (seed-1 4320, /tmp/opencode/m1probe3): baseline 17 surv / food
  29 / fish ≤4; (3b) 17 / 28 / 4 / 53 deposits / supply ~90 vs 96; +walk-target
  14 / 25 / supply 74; +chain identical; gate≥3-4 15 / 28 / 0; decide-bank 13 /
  22 / supply 66. **No routing variant flips the ledger.**

**The derived close (why the loop has no entry at GOAL's pinned numbers).**
1. Pop 25 needs supply ≥120/day + a 40-50 birth buffer; berries 80 + crops 16
   = 96 → fish must bank ≥24/day net (the only uncapped source, GOAL L26).
2. ≥24/day net needs the hut (4 ticks/fish = 36/day gross); the no-hut shore
   commute taxes ~32 walk tiles per ~3-4 fish (hunger 70→90 = ~20 ticks of
   carry per walk) → measured ceiling ~4-5 fish/fisher/day × 3 = 12-15/day,
   matching the 12.7 measured — the commute, not the eat rule, caps throughput.
3. The hut is geographically illegal direct (water Manhattan 17 > 12, scratch
   test) and legal only via a chained storehouse #2 (4 hut sites found).
4. #2 costs 15 wood + 6 stone; the wood errand is food-buffer-gated and food
   crashes to 0-6 on house-1's completion day → max wood 10, #2 never opens
   (probe 3). Bootstrapping the errands through the construction phase costs
   ~30 food the 6/day-deficit ledger does not have (§eleventh measured the
   same collapse: 13 survivors).
5. **Chicken-and-egg at zero slack**: the fish economy needs the build, the
   build needs a food surplus, the surplus needs the fish economy. Under GOAL's
   pinned constants (L27), the stock start (L5) and the placement rules (L40),
   seed 1 has no measured entry — this is a derivation from GOAL's own numbers,
   not a measurement of a failed attempt, and it is the 13th independent
   confirmation of the same wall.

**Verification (for the record):** probes above ran on /tmp/opencode/m1probe3
(tree untouched); baseline `sh checks/G4M1.sh` red Tomas/Rosa/Hugo re-confirmed
once this session. No repo edit is proposed as a fix: the escalation is the
lead's item-vs-check judgment with the cost table (chain = 23 wood + 6 stone +
30 work + the errand phase; hut = 8 wood + 10 work; banked-fish ceiling 12-15
/day no-hut vs ≥24 needed).

**Dead ends added (round 3):** fullest-bush walk-targeting ON the banking shape
(14 survivors, supply −16/day — the §sixth lever is negative with banking, not
merely neutral); bank-gate ≥3-4 with decide suppression (5-7 deaths — the ≥1
forced walk is optimal); chain phase-order as-is (bit-identical — wood errand
food-gated, max wood 10); "geography walled" refined: direct shore hut illegal
(Manhattan 17 > 12), CHAINED hut legal (4 sites) but unfundable at zero slack.

VERDICT: unknown — the remaining act is not an edit but the lead's
item-vs-check judgment: the derived close (5 steps above) says pop ≥25 on
seed 1 needs a GOAL amendment (a fish source that does not need a build, or a
placement/constant change) — a human act per PLAN §Rulings. If the loop wants
one more measurement before ruling: bootstrap the wood errand for ONE villager
after day ≥5 and food >20 on the (3b) tree (un-gated-by-buffer, gated-by-day):
(a) pop survives to the chain and fish banks ≥12/day → the loop has an entry
and the item is a multi-session build; (b) food 0 before day ~15 / survivors
<17 → the derivation stands and the amendment is the only path.

### Round 2 opener (session 2, 2026-12-22)

Round 1 pinned the root cause (eat-own-catch routing, §3 above) and drafted a
next experiment: apply the (3b) diff on a /tmp copy, run seed-1 4320, check
`max(stock.fish)` and `survivors`. Round 2 executes that probe and reports
outcome (a) or (b). GOAL.md re-read this round: L26 (fish 6 ticks / 4 near
hut), L29 (deposit adjacent; routine eating takes storehouse food when next to
it AND carrying none; capacity = sum of storehouses, 100 each), L48 (birth
gate 2 food/villager, score ≥50 both, free bed, 3-day cooldown per house).
No external target — original game (GOAL L20-21), so no web/reference compare
is possible; wiki [[Village world]] §twelfth-session carries round 1's
diagnosis.

### Round 2 findings — the (3b) probe ran; result (b), and the binder moved

Probe applied verbatim on a /tmp copy (`/tmp/opencode/m1probe`, tree untouched):
engine eat-suppression for fish carriers + bank-walk fallback + `CarryFish>=1
&& Hunger<HealthHungerAt` gate + sustain un-gated for `Job=="fisher"`.
`oe-probe run --seed 1 --ticks 4320 --metrics m.json` (8s/run), vs the
committed-tree baseline:

| metric | baseline | probe |
|---|---|---|
| survivors | 17 | 17 |
| starved | Tomas/Rosa/Hugo | Remy/Juno/Hugo |
| fish actions/30d | 115 | **381** (3.3×) |
| move_to/30d | 1172 | 2206 (1.9×) |
| deposits | ~0 | 53 |
| max(stock.fish) | ≤4 | 4 |
| food trajectory | caps 20-29 | 28 → 0 by day ~21 |
| houses / pop | 1 / 20 | 1 / 20 |

- **Round 1's outcome (b), half confirmed, half falsified.** Fishers do NOT
  die on the bank-walk (17 survivors, same as baseline) — the hunger-budget
  fear is falsified. Banking is mechanically live (381 fish actions, 53
  deposits, Fish column moves). But the ledger stays ≈6/day negative: supply
  ≈ berries 64 + crops 13.5 + fish 12.7 ≈ 90 vs demand 96 (§eighth-session
  conservation, our build: …).
- **New measurement: the bank-walk's tick cost is the throughput cap.** 381
  fish actions = 2286 fishing ticks / 30d ≈ 76 ticks/day of fishing across
  2-3 fishers ≈ 5 fish/fisher/day vs the 24/day theoretical (6 ticks/fish,
  144 ticks/day). move_to doubled: each bank trip is a ~32-tile round walk
  (storehouse 16-23 tiles from the shore), so fishers spend ~70% of ticks
  walking. Fixing eat-own-catch un-capped the source but the commute eats the
  surplus — the §fifth-session "16-tile commute" bottleneck, now measured on
  the banking shape too.
- **What would flip the ledger** (GOAL-legal, uncapped): fish throughput per
  walker-tick. Shore-side fishing hut (4 ticks/fish → 36/day) needs the hut
  within 12 tiles of a storehouse (GOAL L40) — the far shore is 19 (§eleventh
  wall) — or more fishers sharing the commute. Neither is a one-line edit;
  the canal/lake geographies that would legalise a shore hut measured
  net-negative (§tenth/§eleventh).
- **Untested combination:** the probe's banking + the berry walk-targeting
  lever (§sixth-session measured potential +14.7/day; later sessions called it
  ledger-neutral WITHOUT banking). 90 + 14.7 = 105 > 96 would flip the ledger
  with fish alone at today's throughput. This combination is not on the dead
  map and is the cheapest remaining probe (both halves already drafted).

### Round 2 verdict inputs

- Root cause (updated): the binder is **total supply ≈90/day vs demand 96/day**
  (engine.go:381 `villageSurplus` gate sits above it, so the evening-walk and
  sustain levers stay shut; village.go:449 birth gate 2×pop stays shut). Eat-
  own-catch (engine.go:390/856, llm.go:141/1034) is real and the (3b) diff
  fixes it, but fixes only 12.7 of the missing ~30 fish/day; the bank-walk
  commute (storehouse 16-23 tiles from shore, GOAL L40 12-tile building rule)
  caps fish throughput at ~5/fisher/day.
- Dead end added: **bank-walk alone** (3b diff verbatim): fish 3.3×, deposits
  53, survivors 17, food 0 by day 21 — ledger still ~6/day short. Not a
  close: it is the throughput half that is missing.
- Verification of the next experiment: /tmp copy, apply (3b) + berry
  walk-targeting, `oe run --seed 1 --ticks 4320 --metrics m.json`; read
  `jq '[.days[].stock.food]|max'` (expect >40 if the ledger flips) and
  `survivors:` (expect ≥20). Outcomes in the verdict below.

### Round 1 (session 12)

Increment: "M1 The village sustains itself for 30 game days on the stub — the MVP"
(check: `sh checks/G4M1.sh`); lineage = every M1* item (M1 open, M1e blocked `- [!]`).
Investigated on the committed tree (12+ prior attempts). Baseline re-run this session:
`sh checks/G4M1.sh` rc 1 — `PASS TestVillageWorld`, `PASS metrics day rows`,
`FAIL villagers starved: Tomas/Rosa/Hugo`.

### Scope notes

- No external reference exists: GOAL.md L20-21 declares OpenEmergence an original
  game — GOAL.md is the target spec; `openloop firstdiff` and web searches have no
  target to compare against (ruled out, not skipped).
- The check itself is strict and stays red by design until M1 lands (PLAN §Rulings).

### (1) Verified arithmetic (code-verified this session, file:line)

- Demand: hunger +1/tick even while sleeping (`engine.go:101-103`), EatRelief 30
  (`sim.go:32`) → 4.8 meals/villager/day → **96/day at pop 20, 120/day at pop 25**.
- Berry supply ceiling: 20 bushes, BushCapacity 5 (a buffer, not a cap),
  BushRegrowEvery 36 (`sim.go:29-30`, `engine.go:165-175`) → steady state
  **80/day**, regrow-bound.
- Field: 16 tiles, 288-tick dry ripen; measured ≈13.5-16/day, tending-throughput
  bound (§eighth session).
- Fish: 6 ticks/fish = 24/day/fisher, 4 ticks near a hut = 36/day/fisher
  (GOAL L26); GOAL caps **no** fisher, hut or fish tile.
- Birth gate: `Food+Fish ≥ 2×Survivors` (`village.go:449`, BirthFoodPerVillager 2),
  plus mutual score ≥50 (`village.go:387`), a free bed in a shared finished house,
  3-day per-house cooldown.
- Eat-own-catch: routine meal fires at hunger > HungerRoutineAt while carrying
  (`engine.go:390`); the meal eats carried berries first, then carried fish
  (`engine.go:856`: `if v.Carry <= 0 && v.CarryFish > 0`). The stub's decide
  sends any hungry fish-carrier to eat in place (`llm.go:141-145`).

### (2) Theories on record, tested against evidence

- **T1 Malthusian break-even** (HINTS §1, §eighth): supply ≈90 vs demand ≈96;
  all four red legs flow from it. **Supported** — the eighth session's conservation
  counters close with leak 0; the deficit is structural, not a bug.
- **T2 the three M1e levers** (berry walk-targeting, plots, metToday) each
  insufficient. **Supported** by §sixth–eighth measurements; not re-litigated.
- **T3 geography** (lake §tenth, canal §eleventh) net-negative alone and bundled.
  **Supported** for those two shapes (forage-zone cutting); does not generalize to
  "fish unreachable" (see T4).
- **T4 "pop ≥25 unreachable in this stub"** (§eleventh close). **NOT established** —
  it is a measurement of this stub's routing, and the lead already withdrew the
  "arithmetically unreachable" ruling the same day (PLAN §Rulings 2026-12-22:
  "measurements of this build prove nothing about reachability"). The §eleventh
  session itself records "Not a false premise (GOAL fish uncapped)". Its own numbers
  contradict the dead-fish claim: fisher sustain landed **1917 fish actions/30d**
  (§eleventh) and 306 fish/30d (§fifth) from ONE fisher — throughput ≈10 fish/day,
  i.e. the catch exists; it is eaten in place and never banked.

### (3) Root cause — the eat-own-catch routine is OURS, not GOAL's

The four red legs are one loop off the food ledger (stock caps ≈29 < the 40
birth gate, `village.go:449`; the evening-walk meeting rule and the stone
errand are both gated above the subsistence line, `engine.go:381`), and the
ledger caps because the one uncapped GOAL food source (fish, L26) is consumed
as subsistence by a routing rule no GOAL line mandates:

- `engine.go:390` — the routine meal fires at hunger >70 (`HungerRoutineAt`,
  `sim.go:39`) wherever the villager stands while carrying food OR fish;
- `engine.go:856` — the meal eats carried fish once carried berries are gone;
- `llm.go:141-145` — the stub's decide sends any hungry fish-carrier to eat
  in place;
- `llm.go:1034` — the fisher's bank gate (`CarryFish >= fishDepositAt(2) &&
  Hunger < 65`) closes before carry accumulates (meal cycle ≈30 ticks gives
  ≈0.8 fish; §3 measured the bank-walk as an identical-state-hash no-op:
  "CarryFish never reaches 2 at hunger <65 — the fisher eats its catch first").

Widening the bank gate alone is provably dead (§5 measured `<90` dead): the
engine routine at `engine.go:390` needs no decision — it eats the catch
mid-walk 6 ticks after hunger crosses 70. GOAL L26 only says "eating a fish
lowers hunger by 30"; L29 says routine eating takes STOREHOUSE food when next
to one and carrying none. Nothing mandates eating carried fish in place.

Fisher throughput is not the bottleneck (§5: 306 fish/30d with the committed
sustain rework e7b15df; §11: 1917 fish actions/30d, and camping banked fish to
23). The surplus per fisher ≈ catch − own meals ≈ 10 − 4.8 ≈ 5.2/day if the
catch banks; §11 shows banking is mechanically reachable — its failure was the
hand allocation (hut/builder/quarrier naming pulled hands off the bushes, food
20→0 by day 9), the zero-slack wall, not banking.

The shared wrong premise across all 12 attempts: **fish = subsistence treated
as a fact** (geography fixes sought instead), plus §11's "pop 25 unreachable in
this stub" — a measurement of this stub's routing, and the lead withdrew the
equivalent "arithmetically unreachable" ruling the same day (PLAN §Rulings
2026-12-22). GOAL's own numbers leave pop 25 open: fish surplus uncapped, the
birth gate is a transient stock condition, 3 houses × the 3-day cooldown carry
5 births inside 30 days. The wall is the hand economy at zero slack — measured
once (§11), never derived as impossible.

### (3b) The untried shape (not on the dead map) + exact edit draft

Suppress the in-place meal for fish CARRIERS so they walk to the existing
storehouse (deposit needs only adjacency, GOAL L29 — no geography change; the
12-tile rule binds building placement, not walking), deposit, then eat from the
storehouse via the carry-0 routine branch (`engine.go:394`, already exists).
Why untried: §3 widened the gate without suppression (hijacked mid-walk); §5's
eat-order probe reordered berries-vs-fish (no-op — fishers carry no berries);
§4's shore errand predated sustain + banking; §11's camping banked but kept the
naming collapse. Hunger budget: fisher starts the walk at ≈65, +16-20 walk
ticks, arrives ≈85 (under HealthHungerAt 90, `sim.go:42`), deposits, eats
(−30). Rosa's death was the un-suppressed version of this walk.

```diff
--- a/internal/sim/engine.go  (routine meal, ~line 390)
-		if v.Hunger > HungerRoutineAt && (v.Carry > 0 || v.CarryFish > 0) {
+		if v.Hunger > HungerRoutineAt && v.Carry > 0 && v.CarryFish <= 0 {
 			events = append(events, w.routineAction(i, Decision{Action: "eat", Reason: "hunger above 70 with food carried"})...)
+		} else if v.Hunger > HungerRoutineAt && v.CarryFish > 0 {
+			// GOAL L29: a fish carrier banks at the storehouse and eats there
+			// (carry 0 → the routine meal below); the in-place meal ate the
+			// catch before it banked. Fallback: no storehouse in reach → eat.
+			if nsx, nsy, ok := w.nearestStorehouseFor(v); ok {
+				events = append(events, w.routineAction(i, Decision{Action: "move_to",
+					Target: fmt.Sprintf("%d,%d", nsx, nsy), Reason: "banking the catch"})...)
+			} else {
+				events = append(events, w.routineAction(i, Decision{Action: "eat", Reason: "hunger above 70 with fish carried"})...)
+			}
 		} else if v.Hunger > HungerRoutineAt && v.carryTotal() == 0 && ...
--- a/internal/llm/llm.go  (fisher bank gate, line 1034)
-		if v.CarryFish >= fishDepositAt && v.Hunger < 65 {
+		if v.CarryFish >= 1 && v.Hunger < sim.HealthHungerAt {
```

plus: un-gate the committed sustain work-state (e7b15df) for `Job=="fisher"`
only (§5's fish-only variant measured 14-16 survivors WITHOUT banking — the
banking is what makes the throughput positive). `routineAction` routes through
`execute`, which carries `move_to` (engine.go:710); the engine needs a
nearest-storehouse helper (the view already computes it, engine.go:1434).
Roughly 30 lines; it does NOT touch terrain, the stock world, or any constant
(GOAL L27 safe).

### (4) Verification command

Today: `sh checks/G4M1.sh` → FAIL Tomas/Rosa/Hugo (rc 1), survivors 17,
`state: a8029c0ea6b8ce20` (re-run this session). Probe on a /tmp copy:
`go build ./cmd/openemergence && ./oe run --seed 1 --ticks 4320 --metrics m.json`
then `jq '[.days[].stock.fish]|max' m.json` (expect ≥10 if fish banks; 0-23
today) and `grep '^survivors:' ` (expect ≥20; <17 means the walk kills the
fishers). Final gate: `sh checks/G4M1.sh` all four legs + `./verify.sh` green.

### (5) Dead ends (carried from HINTS §M1e(5) + wiki; do not repeat)

fisher bank-walk (gate-widened, without eat-suppression), hungry-fisher
errand (§4), farm-plot bootstrap errand (×3), pantry errand, dedicated-farmer
cycle, hungry storehouse walk, day-1 errand gate, farmer residue, ungated
sustain (12-13 survivors — without banking), bank-walk distance gate (no-op),
fishDepositAt 2 vs 8, bank gate <90 (without suppression), berry
arrival-retarget, lake geography alone (§tenth), canal+routing bundled
(§eleventh, 13 vs 17), plot-first phase order, unbuffered stone errand,
day-2 single plot, shore-locked fisher (§7: ledger-neutral 1:1 swap), fisher
eat-order berries-before-fish (§7: no-op — fishers carry no berries),
bank-walk alone (Round 2 probe: (3b) diff verbatim — fish 115→381/30d, 53
deposits, Fish max 4, survivors 17, food 0 by day 21; ledger still ~6/day
short — the commute, not the eat rule, caps throughput).

VERDICT (round 1, superseded by the Round 2 verdict below): unknown — the root
cause is pinned (eat-own-catch routing, file:line
above) and one untried edit shape is drafted, but the zero-slack hand economy
has been measured to collapse every banking variant once (§11), so no single
edit is confidently known to pass all four legs.

**Next experiment (throwaway probe on a /tmp copy, no repo change):** apply the
(3b) diff — engine eat-suppression for fish carriers + bank-walk fallback +
`CarryFish >= 1 && Hunger < HealthHungerAt` gate + sustain un-gated for
`Job=="fisher"` only — and run seed-1 4320 with metrics. Outcomes:
- **(a)** `max(stock.fish) ≥ 10` and `survivors ≥ 20`: fish banking is a live
  ledger route; the rework proceeds as geography-free (bundle with the
  evening-walk gate and errand convergence for the house chain) — the check's
  pop ≥25 premise has an engine path.
- **(b)** fishers die on the bank-walk (`survivors < 17`, hunger-100 deaths at
  the shore/storehouse leg) or `stock.fish ≤ 5`: the walk's hunger budget
  (≈85 arrival vs HealthHungerAt 90) is too tight and the §11 hand-economy wall
  stands — escalate to the lead's item-vs-check judgment: pop ≥25 on seed-1
  needs geography or constants beyond the session budget (a GOAL amendment is a
  human/lead act), and the "unreachable" measurement becomes a derivation worth
  ruling on.
Either outcome retires the "fish = subsistence is forced" premise for good.

### Round 2 verdict (session 13)

The Round 1 experiment ran (table above): result (b) on the `stock.fish ≤ 5`
branch — banking live (381 fish actions, 53 deposits), fishers alive, but the
ledger ~6/day short and food 0 by day 21. The "fish = subsistence is forced"
premise is retired for good; the binder is now measured: supply ≈90 vs demand
96, fish throughput capped at ~5/fisher/day by the 32-tile bank commute
(storehouse 16-23 tiles from shore; GOAL L40's 12-tile rule keeps a shore hut
illegal on the far shore, and the canal/lake geographies that would legalise
it measured net-negative §tenth/§eleventh).

VERDICT: unknown — **next experiment:** on a /tmp copy apply the (3b) diff
(already drafted, measured above) PLUS berry walk-targeting (the §sixth
session's +14.7/day-potential lever: stop walking villagers to empty/
contested bushes on arrival — the 440 empty-bush gathers/30d, 17.5% waste);
run seed-1 4320 with metrics; read `jq '[.days[].stock.food]|max'` and
`survivors:`.
- **(a)** max food > 40 and survivors ≥ 20: the ledger flips on the
  untried combination (berries × banking); proceed to the births/houses half
  (score ≥50 meetings, beds, 3 houses = stone errand) — the check's pop ≥25
  has a derived path and the item is a multi-session whole-economy rework,
  not a dead end.
- **(b)** food still declines: berry potential was ledger-neutral for a
  reason the §sixth measurement missed; the only uncapped source left is fish
  ticks-per-walker (hut/canal geography, measured net-negative twice) →
  escalate to the lead's item-vs-check judgment with the derived numbers
  (supply 90.2 vs demand 96; every GOAL-legal source measured).

## M1e

Increment: "M1e The village sustains itself — lift the food ledger and the meeting
rule together" (check: `sh checks/G4M1.sh`). Investigated on tree f9d37f2; every
number below is measured on this box (seed-1 4320-tick stub run, ~7s per run).

### (1) Root cause — one structural fact, four red legs

The village sits at a Malthusian break-even: supply ≈ 90/day (berries ~69 + field
~17 + fish ~4) against demand ≈ 96/day at pop 20 — hunger +1/tick
(`internal/sim/engine.go:101`), EatRelief 30 (`internal/sim/sim.go:32`) → 4.8
meals/villager/day; berry cap 80/day (20 bushes `sim.go:28` × 1 berry/36 ticks
`engine.go:165-175`). Measured max storehouse stock: **29**. Every check leg fails
off that one fact:

- **Nobody starved** — red: Tomas (tick 1036, day 7) hunger-spiral — hunger pinned
  100, wandering empty bushes 20,63→29,58, storehouse held 23; Rosa (tick 1268,
  day 8) the fisher — 16-tile shore commute, eats her own catch; Hugo (tick 2786,
  day 19) an errand hand pulled 20+ tiles from food. The food exists; the dying
  cannot reach it.
- **≥3 houses** — red: house1 lands day 20 (the golden ceiling
  `TestHouseFinishesByDay20InStockRun`); houses 2-3 each need 10 wood + 4 stone,
  and the stone errand spreads 22 ticks/stone and is gated on the food buffer
  (`stockFoodAt` 12, `internal/llm/llm.go:93,335`) — food crashes to 0-6 on
  house1's completion day (measured 14→2, then 0-9 for the rest of the run; the
  build phase pulls hands off the bushes and the stock never recovers) so the
  errand is buffer-dead for ten days and stone stalls at 3-7. The view's phase order (`engine.go:1393-1409`) offers the plot only after
  house1, and the stub proposes only when `buildReady` (`internal/llm/plan.go:346-349`)
  — wood 0-2 after house1 — so the plot site opens day 29-30 at the earliest.
- **pop ≥25** — red: births 0. The birth gate (`internal/sim/village.go:449`:
  Food+Fish ≥ 2×Survivors = 40) never opens (max 29); couples need ≥50/50
  (`village.go:472`, TalkRelation +5/talk `relation.go:18` → 10 talks/pair) —
  measured village max 25; the evening walk-home meeting rule
  (`engine.go:293-324`) is gated `Food+Fish > 2*alive` — it never fires, so
  housemates never co-locate; `metToday` (`engine.go:269-270`) caps talks at one
  per pair per day.
- **survivors ≥25** — red: 17 (baseline `state: a8029c0ea6b8ce20`).

### (2) Exact edits measured this session — all dead, recorded so no session retries them

Three throwaway probes on a copy (method: the wiki's measured-map style), each a
5-15 line diff to `engine.go`'s phase switch (`engine.go:1393-1409`):

- **plot-first phase order, cap 3** (`case plots < 3 && w.village.Wood >= 4:
  buildKind = "farm_plot"` ahead of the house case, house/storehouse gated
  `!sitesBusy`): **14 survivors, 0 houses, 6 deaths** (days 5-11). The early sites
  drain food (site-adjacent villagers routine-eat the storehouse; errand hands off
  the bushes) and the house chain dies — the proactive stone errand is
  food-buffer-blocked (stockOK) once food crashes, so no house site ever opens.
- **plot-first + un-buffered stone errand** (quarry gate `(stockOK ||
  v.VillageStone < stoneNeed("house"))`, `llm.go:339`): **worse — 6 deaths by
  day 11.** Early errands pull hands off the day-0-2 food establishment (the
  NOTES' measured "day-1 errand gate" again).
- **day-2 single plot** (`case w.tick >= 2*DayTicks && plots < 1 &&
  w.village.Wood >= 4` ahead of the house case): 3 deaths (days 5-7), plot built
  day 9 — but its +8 tiles are **never fully tended** (field 24 tiles, planted
  8-19/24, harvests 4-11/day: the 3-5 farmers are at tending capacity, hunger and
  errands pull them off), stone stalls at 3 < 4 (house chain dead, house 0 at day
  30 — the day-20 golden would fail), max stock 23 < 40. **The plot lever does not
  lift the ledger**: +8/day needs tending capacity the village does not have.

These join the wiki's dead-routing map ([[Village world]] §M1e's six sessions):
fisher commute/bank-walk/hungry-fisher, farm-plot bootstrap errand (three ways),
pantry errand, dedicated-farmer cycle, hungry storehouse walk, day-1 errand gate,
farmer residue, ungated sustain, berry arrival-retarget/fullest-bush window.
**No single edit passes the check; the four legs are one closed loop** (ledger →
birth gate → meetings → births; sites/errands pull hands off the ledger).

### (3) Smallest experiment (no exact edit can be pinned down) + verdict for the loop

The arithmetic the measurements leave, derived from GOAL's own numbers (PLAN
§Rulings' ruling form): demand at pop 25 = 120/day. Max supply = berries 80 (GOAL)
+ field 16 (GOAL 4×4, tending-capped ≈22 measured) + 3 plots × 8 (+24 — requires
tending capacity measured dead and the house chain measured broken by plot
activity) + fish ~10 (sustain-gated, commute-dead at seed-1 geography). Realistic
max ≈ 96-106/day < 120/day. **Pop 25 has zero realistic margin at GOAL's numbers
on seed 1's geography**; the wiki's "measurement ≠ reachability" caveat stands for
fish (throughput uncapped by GOAL), so this is a judgment input, not a ruling.

Two experiments decide it, cheapest first:

- **E1 — the ledger-ceiling pin (one extra test, `internal/sim`)**: run seed 1
  4320 ticks; assert `max(Food+Fish) >= 2*20` across day rows. Red today (29).
  It codifies the number every lever must clear: a proposed lever that leaves the
  stock under 40 cannot unlock births — stop and escalate. Green only if a lever
  truly lifts the ledger. Verify: `go test ./internal/sim -run TestLedgerCeiling
  -count=1 -v | grep -q '^--- PASS'` (expect FAIL on the current tree — that is
  the point; the test must be written red-first per the repo's TDD rule).
- **E2 — the fisher eat-order probe (one stub edit, throwaway copy)**: `llm.go:141`
  eat rule — a job-fisher eats carried berries (Carry) before fish (CarryFish) so
  the catch banks (deposit gate `fishDepositAt` unchanged). Untried shape (the
  measured list covers deposit thresholds 2/8 and bank gates 65/90, not eat order).
  Conclude: Fish column > 10/day banked AND survivors ≥ 20 → fish is a live lever,
  bundle it with the day-2 plot and an ungated-for-housemates-only evening walk;
  Fish ≤ 10/day OR survivors < 20 → fish is geographically dead at any stub gate
  and the check's premise (pop ≥25) has no engine path on seed 1 — **escalate to
  the item-vs-check judgment** (NOTES' standing escalation: a premise that is
  wrong, or an item too big for one check; a GOAL amendment is a human/lead act).

### (4) Verification command and expected output

`sh checks/G4M1.sh` — expect today: `PASS: sim unit gate: TestVillageWorld`,
`PASS: metrics day rows`, then `FAIL: villagers starved … Tomas/Rosa/Hugo` (rc 1;
report at `.git/openloop-evidence/G4M1.txt`). A passing edit must flip all four
legs (no starved deaths, `buildings.house` max ≥ 3, `population` max ≥ 25,
`survivors: ` ≥ 25) with `./verify.sh` green (the day-20 house golden and the
`TestSustained*`/`TestHousematesMeetAtNight` pins are regression floors).

### (5) Pitfalls and dead ends (from NOTES.md / wiki — do not repeat)

- Never re-open the measured-dead routings: fisher bank-walk, hungry-fisher
  errand, farm-plot bootstrap errand (gated/BuildKind-keyed — e06c719's decoupling
  is the fix, keep it), pantry errand, dedicated-farmer cycle, hungry storehouse
  walk, day-1 errand gate, farmer residue (case 2 → farmer: 13/7), ungated sustain
  (12-13 survivors), bank-walk distance gate (no-op), fishDepositAt 2 vs 8,
  berry arrival-retarget (ledger-neutral, broke M4Full's give golden).
- The errand's material target must stay decoupled from the open site's BuildKind
  (`errandTarget`, `llm.go:105-110`) — keying it to BuildKind starves the house's
  stone errand behind a zero-material plot (the fourth measured variant).
- The take gate (`siteNeedFillsHold || SiteKind == "house"`, `llm.go:272`) must
  stay — a small site's take rides the pantry (food 20→0 day 1, measured).
- `verify.sh` must stay green: goldens `TestHouseFinishesByDay20InStockRun`
  (house ≤ day 20), `TestSustained*`, `TestHousematesMeetAtNight`, the M4/M5/M7
  surfaces. Any lever that breaks the day-20 house golden is dead (houses 2-3 then
  cannot finish by day 30 either).
- Append-only records: NOTES.md/MILESTONE-MET are appended, never overwritten
  (the REJECT precedent, LESSONS). Artifacts under /tmp/opencode, never the repo.
- The check itself is strict and is never loosened (PLAN §Rulings: its red is the
  recorded GOAL gap); a session that cannot pass it escalates — it does not relax
  it, and it does not claim MILESTONE-MET.
## M1 (consultant grok-4.7-high, 2026-12-22)

The check fails on starvation first: seed-1 4320 ends with Tomas, Rosa, and Hugo starved, 17 survivors, 1 house, pop 20, births 0. `TestVillageWorld` and the metrics day-row shape pass.

## Theories vs this run

| Theory | Evidence |
|---|---|
| Ledger ~90 vs demand 96 | Partial. Realized food is ~69 berries/day (2511 gathers, 448 empty) + ~17 crops. Fish is ~14 fish / 30d, not 3.8/day: 86–115 **ticks**, 6 ticks per fish. |
| Deaths = empty pantry | Days 7–8: storehouse food **23 then 27** while Tomas and Rosa starve seeking berries. Day 19: food **14→2**, Hugo starves. |
| Eat-own-catch / commute | `stock.fish` is **0 every day**. Fishers barely work (sustain never runs). Commute is not the current binder. |
| Lake/canal geography | Prior probes; not the committed-tree failure. |
| “Pop 25 unreachable” | Measurement of this stub. Lead already withdrew that ruling. |
| Banking (3b), walk-target, ungated sustain, hungry storehouse walk | Already measured dead or short of the ledger. |
| Chicken-and-egg hut chain | Never entered. Day 29 opens a plot site; houses stay 1. |

## (1) Root cause

Hungry empty-handed villagers only walk to berries (`internal/llm/llm.go:211-216`, `internal/llm/plan.go:151-152`). Carry-less hunger does not send them to the storehouse. Night routine sleep (`internal/sim/engine.go:427-428`) then holds them; health drops while hunger > 90 (`engine.go:122-123`); the need ask skips sleepers (`engine.go:461-462`). Tomas’s last acts: empty gather, seek food, sleep, die.

That leaves storehouse food unused on days 7–8, so `Food+Fish` peaks at **27**. Births need 40 (`internal/sim/village.go:449`). The same 27 keeps `villageSurplus` false (`engine.go:381`), so `sustainWork` never advances fish/chop (`engine.go:438-439`) and the 21:00 home walk never fires (`engine.go:293-300`). Fish stay unbanked; scores stay below 50.

House 1 finishes day 19. Stub house `take` is allowed when the need does not fill the hold (`internal/llm/plan.go:261`). Engine `take` fills the rest of the hold with food (`engine.go:1091-1101`). Eight takes, food 14→2. Wood errands need storehouse food ≥ 12 (`internal/llm/llm.go:93`, `plan.go:233`). Wood stays 0–4, so houses 2–3 never start. After one house the view asks for plots first (`engine.go:1397-1399`).

## (2) Exact edit

No single edit is evidenced to clear nobody-starved, ≥3 houses, and pop ≥25. A take-side food-ride stop is the smallest post-house repair, and it still leaves the day 7–8 deaths:

```diff
--- internal/sim/engine.go
+++ internal/sim/engine.go
@@ -1088,8 +1088,11 @@
 			if ts > w.village.Stone {
 				ts = w.village.Stone
 			}
 		}
 		tf := n - tw - ts
+		if tw+ts > 0 {
+			tf = 0 // construction take hauls materials only
+		}
 		if tf > w.village.Food {
 			tf = w.village.Food
 		}
```

## (3) Verify

`sh checks/G4M1.sh`  
Expected for a real close: `PASS` on all legs, nobody starved, houses ≥ 3, survivors ≥ 25.  
Today: `FAIL: villagers starved in the outcome-1 run: Tomas/Rosa/Hugo`.

## (4) Dead ends

Lake/canal terrain edits; ungated sustain; hungry storehouse walk at 70/85; (3b) banking alone; banking + fullest-bush walk-target; plot-first / plot bootstrap; widening `fishDepositAt` without changing eat/sustain; treating 80+16=96 as a proof pop 25 is impossible; counting fish ticks as fish.

**VERDICT: unknown**  
Next experiment: at each starved death, dump hunger, health, carry, sleeping, storehouse food, distance to storehouse, and whether any berry tile is reachable.  
- Sleeping, hunger > 90, storehouse ≥ 20, berries reachable: overnight forage miss is the first-leg cause; a last-resort pantry walk or a hunger exception to night sleep is the lever (keep goal-3 night routine intact unless the dump forces it).  
- Awake, no reachable berries, storehouse ≥ 20: bush targeting/contention.  
- Carry > 0: the eat routine at `engine.go:390` did not fire.  
- Storehouse ~0: the ledger, not routing, killed them.

## M2b

Increment: "M2b The need rule's plentiful class, proven on the run — restore
`checks/G4M2.sh` to GOAL outcome 2's own comparison" (check: `sh checks/G4M2.sh`).
The restoration landed (d81cfdf): the script carries GOAL's comparison beside the
five landed legs and CHECKS.md's M2 bullet is updated. The check is red on one
leg only, by design: `FAIL: no day with food/pop > 5 exists …; max food/pop 1.5`
(rc 1, re-run this session). The item says "red until M1's run carries a
plentiful day" — this section pins why, what the required change is, and why no
single edit can be pinned.

### (1) Root cause — the plentiful class needs a food surplus the ledger cannot make; file:line

The check's two red legs (plentiful-day existence, plentiful/scarce share
comparison) hinge on one fact: **no day of the seed-1 4320 run holds
`stock.food/population > 5`** (max 1.5 — food peaks 27 at pop 20).

- The demand side is pinned by goal-1's constants: hunger +1/tick
  (`internal/sim/engine.go:101-103`), EatRelief 30 (`internal/sim/sim.go:32`) →
  `pop × DayTicks/EatRelief` = 96 food/day at pop 20 (`internal/sim/supply.go:35`).
- The supply side is berry-capped: 20 bushes × 1 berry/36 ticks = 80/day
  (`internal/sim/sim.go:29-30`, `engine.go:165-175`), measured ~64-69 after the
  17.5% empty-bush contention waste; field ~13.5/day (tending-bound); fish ~4/day.
  Conservation closes (wiki §eighth session, leak 0): **supply ≈ 90 vs demand ≈ 96**
  — the village sits at Malthusian break-even; stock never exceeds 27-29.
- The cap arithmetic: one storehouse holds 100 items total
  (`StorehouseCap` `sim.go:65`; `villageCapacity`/`villageFree` `engine.go:1615-1629`;
  deposit refused over the free room `engine.go:1040`), so `food ≤ 100` and
  `food/pop ≤ 5.0` at pop 20 — **never > 5** (the check's band is strict). The
  class needs a second storehouse (cap 200, GOAL L36) **and** a real +80 surplus
  (~+2.7/day net) — or pop < 20 with food ≥ ~96, the same surplus. GOAL pins the
  constants (L27) and the stock world (L5); the surplus is the only way in.
- The need rule is already correct — `jobForNeed` (`internal/llm/llm.go:866-995`)
  names hauler/woodcutter/builder on plentiful days (`food+fish > 5*pop`,
  llm.go:874-884) and a sixth fisher + sixth farmer on scarce days
  (`food < 2*pop`, llm.go:885-993); `TestJobsByNeed` §6 (`village_test.go:88-107`)
  pins the shape. The comparison leg passes on any run that carries a plentiful
  day — **the missing leg is purely the run's class, not the rule.**
- The only uncapped source (fish, GOAL L26) is deposit-dead at scale on seed-1:
  the nearest water-adjacent grass is Manhattan 17 from the storehouse
  ((29,28)→(29,11), §M1 round-3 probe 2 — recorded), a direct shore hut is
  illegal (12-tile rule, GOAL L40), the legal chained storehouse #2 (279 sites,
  4 hut sites within 5 of water) is unfundable at zero slack (max wood across
  the run = 10 = the start stock; the wood errand's target is already met before
  house-1 and its buffer gate dies on house-1's completion day — re-measured
  below: lifting the buffer gate alone is a bit-identical no-op).
- And a fish surplus would not trip the leg anyway: the storehouse meal takes
  **food first, fish once the food is gone** (`engine.go:402-406`), so banked
  fish raises `stock.fish` while `stock.food` stays flat (sweep: fish 23-40 with
  food 20-26) — the check reads `stock.food` only. The plentiful class must be a
  banked **food** surplus (berries/crops beyond consumption) — i.e. the ledger
  itself must flip positive by ~+3/day.

So M2b's red is M1's red: the check rides M1's surplus by design (PLAN §Rulings:
"the restored legs ride M1's surplus"; the ladder orders economy → jobs class →
births), and M1 is the blocked `- [!]` item whose every lever is measured dead
(§M1 above, §M1e below, wiki [[Village world]]).

### (2) The exact edit — cannot be pinned; the required behaviour and the smallest experiment

A 27-setting sweep of the free ledger gates (below) found **no setting above
food/pop 1.5** — the value space is exhausted; the product lacks the behaviour,
not a value. The behaviour M2b needs is M1's chain, in this order:

1. **Open storehouse #2's site after house-1** — the view's phase order
   (`engine.go:1393-1409`) offers house → plot → house → storehouse only when
   `villageFree() < 30`; #2's site must open while the errand can still fund it.
2. **Fund the errand through the food crash** — the wood errand
   (`internal/llm/plan.go:233`) waits on `food+fish >= stockFoodAt` (12,
   `llm.go:93`); food crashes to 0-6 on house-1's completion day, so #2's 15 wood
   never stocks. The errand's target keys to the next phase (`errandTarget`,
   `llm.go:105-110` — keep e06c719's decoupling), so (1) alone retargets it to
   15 wood/6 stone; the funding is the buffer bypass (measured this session:
   buffer-only lift is a no-op because the target is met pre-house-1 — the
   `errandWood` wall; phase-order + funding must land together).
3. **Hut on a chained site** (4 legal sites, §M1 round-3) → 4 ticks/fish →
   24-36/day — the only throughput that flips the ledger (supply 101-113 vs 96).
4. **Fisher banking at scale** — the (3b) shape (eat-suppression for fish
   carriers + bank-walk, `engine.go:390-394`; gate `CarryFish >= 1 &&
   Hunger < HealthHungerAt`, `llm.go:1034`/`plan.go:438`; fisher sustain un-gated,
   `engine.go:438`) **plus** a sustain rescue that keeps the ratchet legs green
   (measured: (3b) alone breaks them on the current tree — surv 15, house20
   false; `OE_SURPLUS_K=1.5` rescues seed-1 but is a lucky fit: surv 14 on
   seeds 2/3/42).
5. Then `stock.food` crosses 100 (~day 10-20), the plentiful class exists, and
   the comparison leg passes through the need rule that already works.

This is a multi-session whole-economy build — the M1 item — not an edit. The
smallest experiment that decides whether the chain has an entry (on a /tmp copy,
tree untouched): **phase-order probe with the errand funding** — offer storehouse
#2 after house-1 (`engine.go:1397` case ahead of the plot case) AND bypass the
wood errand's buffer from day ≥ 5 (one hand, `nameHash%6==0`, the §M1 round-3
shape), on the `OE_BANK3B=1 OE_SURPLUS_K=1.5` tree; run seed-1 4320:

- **(a)** #2's site opens, wood stocks to 15, fish banks ≥ 18/day and
  `max(stock.food) > 100` with survivors ≥ 16 and house by day 20 → the chain
  has an entry; M2b closes by landing the chain (then `sh checks/G4M2.sh` legs
  5/7 flip — verify the plentiful day is **food**-driven, not fish-driven).
- **(b)** #2 never opens, or food crashes to 0 before day ~15, or survivors < 16
  → the zero-slack derivation holds (§M1 round-3's 5-step close) — M2b is blocked
  behind M1 and the loop needs the lead's item-vs-check judgment: block M2b behind
  M1 in PLAN (its own text says "red until M1's run carries a plentiful day"), or
  a GOAL amendment. **A check-weakening rewrite is barred** (QA rejected the
  "fisher+farmer largest on the average day" substitute as a false close —
  NOTES 2026-12-22; the 2026-12-22 false-close precedent; LESSONS REJECT).

### (3) Verification command and expected output

`sh checks/G4M2.sh` — today: five PASS then
`FAIL: no day with food/pop > 5 exists (GOAL outcome 2's plentiful class; red
until M1's surplus + second storehouse); max food/pop 1.5`, rc 1 (report at
`.git/openloop-evidence/G4M2.txt`). A closing change flips the last two legs:
`PASS: plentiful/scarce comparison: a food/pop > 5 day exists, fisher+farmer
share lower there` then `G4M2.sh: PASS (all checks)`, rc 0 — with the ratchet
legs staying green (survivors ≥ 16, house by day 20) and `./verify.sh` green
(`TestHouseFinishesByDay20InStockRun`, `TestSustained*`, `TestJobsByNeed`,
`TestVillageWorld` are the regression floors).

### (4) The sweep — free numbers, ranges, best settings (this session, /tmp copy)

Method: the tree copied to `/tmp/opencode/m2bsweep`, every free ledger gate moved
behind an env knob (`internal/sim/sweep.go`; defaults byte-identical to today —
parity verified: same `state: a8029c0ea6b8ce20`, same metrics as the real tree),
one build, 27 settings on seed-1 4320 + 6 confirmations on seeds 2/3/42, half
the cores (`tools/m2bsweep.sh`, `tools/sweep-run.sh` in the copy). Target metric:
max `stock.food/population` (the plentiful leg's bar is > 5).

Free numbers (real-tree file:line) and ranges tried:

| knob | file:line | default | range tried | result |
|---|---|---|---|---|
| `stockFoodAt` (errand food buffer) | `llm.go:93` | 12 | 6,8,10,14,16,20 | 8/10/14 bit-identical no-op; 6/16/20 reshuffle surv 15/16/15, food/pop stays 1.5; 20 breaks house20 |
| `fishDepositAt` | `llm.go:848` | 2 | 1,4,8 | bit-identical no-op (fish never accumulates without (3b) — re-confirms NOTES) |
| bank hunger gate | `llm.go:1034`, `plan.go:438` | 65 | 55,75,85 | bit-identical no-op (same reason) |
| `villageSurplus` alive floor | `engine.go:381` | 15 | 10,20 | bit-identical no-op |
| `villageSurplus` multiplier | `engine.go:381` | 2 | 1,1.5,3 | 3 no-op; 1.5 surv 14; 1 collapse surv 13, food/pop 1.15 |
| (3b) banking shape | `engine.go:390-394/438`, `llm.go:1034` | off | on | fish 0→7, surv 17→15, **house20 false** — breaks the ratchet on the current tree |
| errand bootstrap (wood, buffer bypass) | `plan.go:233` | off | on | bit-identical no-op — the `errandWood` target wall (10 = start stock pre-house-1), not the buffer |

Best settings by target, and the confirmation seeds (the sweep used seed 1 only):

- baseline: food/pop 1.5, food 27, fish 0, surv 17, house20 true.
- `OE_BANK3B=1 OE_SURPLUS_K=1.5` (best rescue): seed-1 food/pop 1.37, fish 13,
  surv 16, house20 true — **lucky fit**: seeds 2/3/42 → surv 14/14/14,
  house20 false/false/true, food/pop 1.19/1.0/1.0 (fish 23/40/23 banked, food
  flat 22/20/20 — the food-first meal at `engine.go:402-406` keeps `stock.food`
  flat while fish piles up).
- Confirmation baselines (seeds 2/3/42): surv 14/13/17, food/pop 1.22/1.31/1.17.

**Verdict: no setting comes close to food/pop > 5 (max 1.5, the baseline).**
The value space is exhausted; the product lacks the behaviour — a fish economy
that banks at scale (hut-level throughput, geographically dead on seed-1 without
the chained #2) — i.e. M1's chain. The sweep measures this build; it does not
prove the target unreachable (GOAL fish uncapped, L26).

### (5) Pitfalls and dead ends (from NOTES.md / wiki / this sweep — do not repeat)

- **Do not weaken the check.** The plentiful leg is GOAL outcome 2's own clause;
  QA rejected the "largest job group on the average day" substitute as a false
  close (NOTES 2026-12-22 re-opening), and the 2026-12-22 false-close precedent
  bars unruled rewrites. Its red is the recorded GOAL gap, not a bug to shave.
- **Do not retry the measured-dead levers** (§M1/§M1e above + wiki): bank-walk
  alone (6/day short), (3b) + walk-targeting (surv 14), canal/lake geography
  (net-negative ×2 — forage-cutting), farm plots ×3 (net-negative), hungry
  storehouse walk (catastrophe, surv 12), ungated sustain (surv 12-13),
  `fishDepositAt` 2 vs 8 / bank gate <90 (no-op — re-confirmed by this sweep),
  `stockFoodAt` 6/8/12 (no-op or collapse), day-1/day-2 errand gates, farmer
  residue, berry arrival-retarget/fullest-bush window, geography-alone (breaks
  `TestTerrainLakes` + the day-20 house chain + the M5 margin).
- **(3b) alone breaks the ratchet legs on the current tree** (surv 15, house20
  false) — any banking shape must keep house-1 by day 20 and surv ≥ 16; the
  `OE_SURPLUS_K=1.5` rescue is a seed-1 lucky fit (surv 14 on the other seeds),
  not a fix.
- **The plentiful class must be food-driven.** The stub's plentiful band reads
  `food+fish > 5*pop` (`llm.go:874`) but the check reads `stock.food` only; the
  meal eats food before fish (`engine.go:402-406`), so banked fish raises
  `stock.fish`, not the leg. A fish-only surplus fails the leg with the stub
  already in its plentiful band.
- **The errand's material target must stay decoupled from the open site's
  BuildKind** (`errandTarget`, e06c719) and the take gate
  (`siteNeedFillsHold || SiteKind == "house"`, `llm.go:272`) must stay (a small
  site's take rides the pantry — food 20→0 day 1, measured).
- **Constants are not free**: EatRelief 30, hunger +1/tick, bush regrow 36, the
  stock world (20 villagers, 20 food + 10 wood) are GOAL-pinned (L27/L5) and
  pinned by the goal-1/3 checks — never change them in the product; a scratch
  copy may vary them only to report which one holds the target back (NOTES.md
  standing rule).
- Append-only records: NOTES.md/MILESTONE-MET/HINTS.md are appended, never
  overwritten (LESSONS REJECT precedent). Artifacts under /tmp/opencode, never
  the repo. The sweep copy lives at `/tmp/opencode/m2bsweep` (scripts under its
  `tools/`); the real tree is untouched.

## M5b

Increment: "M5b Births land on the run — restore `checks/G4M5.sh` to demand the
seed-1 4320 run's day rows carry births > 0" (check: `sh checks/G4M5.sh`). The
restoration landed (b076d5f): the script carries the run-level births legs (a
day row with births > 0 + a feed `have a child` line) beside the landed legs,
and CHECKS.md's M5 bullet is updated — QA's finding (the script still retired
the legs) is addressed. The check is red on the births leg only, by design:
three PASS then `FAIL: no day row carries births > 0 …; max births/day 0`, rc 1.
This section pins the root cause (correcting the recorded ledger-only story),
the cause-removal evidence, and why the item is blocked behind M1.

### (1) Root cause — the birth gates are the binder; the score gate survives food-gate removal; file:line

The births leg's red: no day of the seed-1 4320 run carries births > 0 (max 0).
The birth rule (`dayTurnVillage`, `internal/sim/village.go:435-483`) needs, per
house per day: the food gate `Food+Fish >= BirthFoodPerVillager*Survivors`
(`village.go:449`, = 2×surv = 40 at pop 20); a finished house with a free bed
(`village.go:452-461`); a couple scoring each other `BirthScoreMin`
(`village.go:472`, = 50); the 3-day cooldown (`village.go:456`). Baseline
re-run this session: max `Food+Fish` = **27 < 40** (the ledger's Malthusian
break-even, supply ≈90 vs demand ≈96), births 0, surv 17, state
`a8029c0ea6b8ce20`. House-1 lands day 19-20, so beds exist for the last ~10
days — the gates are the only blockers.

Cause-removal (scratch copies under /tmp, GOAL-fixed constants varied per the
standing rule — only to report which gate holds the target back):

- **Both gates forced open** (`BirthScoreMin` 50→0 AND `BirthFoodPerVillager`
  2→0, `village.go:387-388`), stock ledger (`/tmp/opencode/m5bprobe2`):
  **births 4** on days 20/23/26/29 (the 3-day cooldown), `have a child` ×4,
  surv 17. So the gates are the binder and the ledger is what keeps them
  closed — with the gates open, the house births on schedule.
- **Only the food gate forced open** (`BirthFoodPerVillager` 2→0) + the
  evening meeting walk ungated (`engine.go:300` → `true`), score gate still 50
  (`/tmp/opencode/m5bprobe`): **births 0, maxrel 5** — the food gate is NOT the
  sole binder; the score gate (`village.go:472`) blocks. Even with food
  plentiful (storehouse 5000) and the walk ungated, the house-1 adults scatter
  on forage/work (day-turn positions 42,24 / 34,45 / 30,44 — the house is
  ~29,25), the top mutual score stays 5, and 12 still starve (the routing
  cannot deliver food — "the food exists; the dying cannot reach it").

So the recorded cause ("ledger → the food gate `village.go:449` never opens")
is incomplete: the food gate is a co-binder, but the decisive one is the score
gate (`village.go:472`), kept closed by the meeting rule (`engine.go:293-324`,
gated above the subsistence line `engine.go:300`) and the house adults'
scattering (a scattered pair meets at most once a day, `metToday`; recorded
house-1 residents top out at 15/50, `engine.go:283-284`). Both gates are
upstream of the ledger: the ledger must lift (M1) for the food gate to open AND
for the meeting rule to fire (`engine.go:300`) so housemates co-locate, talk
10× (TalkRelation +5, `relation.go:18/72-75`) and reach 50.

### (2) The exact edit — cannot be pinned; M1's economy, and the item is blocked behind M1

No single edit opens both gates on the seed-1 4320 run: the food gate needs the
ledger above 2×surv (M1's economy — every lever measured dead, §M1/§M1e + wiki
[[Village world]]), and the score gate needs the meeting rule to fire and the
housemates to co-locate and talk 10× (the meeting rule is gated above the same
ledger line, `engine.go:300`; ungating it alone is measured dead — starving /
scattered residents still don't co-locate, maxrel 5). The M5b deliverable (the
script + CHECKS.md restoration) is done at b076d5f; the check's red is M1's red
by design (the item says "red until M1's banked stock opens the birth gate and
the house beds take families"). So M5b is blocked behind M1 — the same
item-vs-check judgment as M2b (blocked at e83ab11): the loop keeps assigning an
item whose check cannot pass before M1 lands. The lead should block M5b behind
M1 in PLAN (its own stated dependency); a check-weakening rewrite stays barred.

The scratch diff that proves the gates are the binder (a /tmp copy only — never
the product; these are GOAL-fixed numbers, varied here only to report which
holds the target back):

```diff
--- a/internal/sim/village.go
+++ b/internal/sim/village.go
@@
-	BirthScoreMin        = 50 // each adult scores the other 50 or more
-	BirthFoodPerVillager = 2  // the storehouse holds at least 2 food per villager
+	BirthScoreMin        = 0 // each adult scores the other 50 or more
+	BirthFoodPerVillager = 0  // the storehouse holds at least 2 food per villager
```

### (3) Verification command and expected output

`sh checks/G4M5.sh` — today: three PASS (child rows, TestBirths /
TestStubChildNeverWork, starvation / no-old-age / cap-60) then
`FAIL: no day row carries births > 0 (GOAL 'Families and births'; red until M1
opens the birth gate); max births/day 0`, rc 1 (report at
`.git/openloop-evidence/G4M5.txt`). A closing change (M1's economy) flips the
births leg: `PASS: births land on the run: a day row with births > 0, the feed's
have a child line` then `G4M5.sh: PASS (all checks)`, rc 0 — with the landed
legs staying green and `./verify.sh` green (TestBirths,
TestHouseFinishesByDay20InStockRun, TestHousematesMeetAtNight are the
regression floors). The cause-removal that proves the gates are the binder:
scratch copy with `village.go:387-388` BirthScoreMin=0 + BirthFoodPerVillager=0,
`go build ./cmd/openemergence && ./oe run --seed 1 --ticks 4320 --metrics
m.json`, `jq '[.days[].births]|max' m.json` (expect ≥1; measured 4 on days
20/23/26/29, surv 17).

### (4) Pitfalls and dead ends (from NOTES.md / wiki / this investigation — do not repeat)

- **Do not weaken the check.** The births leg is GOAL's own clause / ACCEPTANCE
  M5; QA rejected the 2026-12-21 retirement as a false close (NOTES 2026-12-22
  re-opening), and the check-weakening rewrite is barred (QA false-close
  precedent, LESSONS REJECT). Its red is the recorded GOAL gap, not a bug to
  shave.
- **Do not redo the restoration.** The script + CHECKS.md restoration landed at
  b076d5f (header rewritten, leg 4 asserts `any(.days[]; .births > 0)` +
  `have a child`); QA's finding is addressed. The remaining red is the run's
  births, not the script.
- **The recorded "ledger → food gate" cause is incomplete.** Cause-removal:
  forcing the food gate (`village.go:449`) open alone gives births 0 — the
  score gate (`village.go:472`, ≥50) is the decisive co-binder (maxrel 5 even
  with food 4865 and the meeting walk ungated). Correct the old note: both
  gates are upstream of the ledger; the score gate rides the meeting rule
  (`engine.go:293-324/300`).
- **Do not retry the measured-dead levers** (§M1/§M1e + wiki): bank-walk alone,
  (3b)+walk-targeting, canal/lake geography (net-negative ×2), farm plots ×3,
  hungry storehouse walk, ungated sustain (surv 12-13), fishDepositAt /
  stockFoodAt variants, day-1/day-2 errand gates, farmer residue, berry
  retarget, geography-alone.
- **Constants are not free**: BirthScoreMin 50, BirthFoodPerVillager 2,
  BirthCooldownDays 3, PopulationCap 60, EatRelief 30, the stock world (20
  villagers, 20 food + 10 wood) are GOAL-pinned (L48/L27/L5) and pinned by
  TestBirths / the goal-1/3 checks — never change them in the product; the
  scratch copy varied them only to report which gate holds the target back
  (both must open; the score gate is decisive after food-gate removal).
- **The abundant-food probe (storehouse 5000) is confounded**: it starved 12
  (the routing cannot deliver food — surv 7), so it does not cleanly isolate
  the gates; the clean cause-removal is forcing the gates (both → births 4 on
  the stock ledger).
- Append-only records: NOTES.md/MILESTONE-MET/HINTS.md are appended, never
  overwritten. Artifacts under /tmp/opencode, never the repo. The probe copies
  live at `/tmp/opencode/m5bprobe` (gates-forced + debug) and
  `/tmp/opencode/m5bprobe2` (both gates forced); the real tree is untouched.
