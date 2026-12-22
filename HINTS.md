# HINTS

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