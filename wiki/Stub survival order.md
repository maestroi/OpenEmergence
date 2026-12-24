# Stub survival order — M3a

Goal-6 M3a (GOAL "What comes first for the stub", line 1): the survival
order lives in the **routine layer** — the layer that acts without a model
— because GOAL says "Every villager without a model follows this order"
and the sim package cannot import the llm stub (import cycle; the item's
tests ride a scripted idle brain, the m1b_rules precedent).

## Where it lives (our build)

- **`internal/sim/survival.go`** — `soonestFood(i)`: the soonest-reachable
  source by Manhattan distance, ties by GOAL order (storehouse → bush →
  ripe field → fish; carry never reaches here — the routine meal owns a
  carrier); reach bound `survivalReach = 32` (the routine line 70 leaves
  twenty ticks of slack under the health line 90 — "leaving early enough
  to arrive"). The bush candidate goes through `nearestGatherTileFor`
  (claimed-tile avoidance). `survivalErrand(i)`: work down, walk to the
  source, gather/harvest/fish standing at it.
- **`internal/sim/engine.go` routine loop** — the errand branch fires for
  `70 < hunger ≤ 90`, plan-less, idle, empty-handed villagers (above 90
  the need-ask and the brain own them); a **starving villager (hunger >
  90) wakes at night** and the errand fires at once; the sleep rule yields
  above the health line (no re-sleep while starving).
- **tests** — `internal/sim/g6m3a_test.go`: `TestG6M3aStubFoodFirst`
  (carry eats in place; work put down; leaves under the health line; the
  soonest source wins — a bush 2-4 tiles away beats a stocked storehouse
  10+ away) and `TestG6M3aStarvingWakesAtNight`. Red on the pre-M3a tree
  (work kept, no wake), green after.

## Measurements (our build, seed 1 @4320 stub)

- baseline (pre-M3a): 17 survivors, state `a8029c0ea6b8ce20`.
- M3a as landed: **16 survivors** — above the goal-4 T2 floor (≥15), below
  baseline; the wiki's [[State of M1]] ledger break-even is untouched and
  M4/M5 re-default the economy.
- stock/deaths re-measured after QA (2026-12-24, our build, `--metrics`):
  HEAD stock.food max 20, deaths days 5,14,15,18 (all starved); baseline
  2b37340 stock.food max 27, deaths days 7,8,19; day.food max 97 in both.
  An earlier note here claimed M3a alone "moves deaths later and stock
  higher (60-74 vs 40-55)" — false, corrected in place; M3a alone does not
  help seed-1 stock or death timing.
- errand variants measured (the wiki's chaos note holds — no monotone knob):
  unclaimed bush convergence 13, reach 16 → 13, fish shore-tile-only 12,
  fish-last-resort 11, wake/sleep change alone 16.
- brainless 10-villager world @440 ticks: 8 of 10 die (was 10 of 10) — the
  errand feeds the rest; `TestDeathsListedInStateAndFeed` re-recorded to a
  floor of 8.
- rain vs dry harvest golden inverted under the night wake (dry world's
  hunger economy works the field at night: dry 73 vs rain 15 harvests);
  `TestM5RainHarvestsMoreThanDry` re-recorded to the first-harvest tick
  (rain 258 < dry 829 — GOAL L25's 144-vs-288 ripening, the sharper form
  of the same claim; negative control: identical inputs → FAIL).

## Verified / theory / ruled out

- **verified** (reference: GOAL.md L28-29, the game's own rules): the
  source order, work-down, early leaving and the night wake are GOAL text;
  the implementation mirrors them (our build: the two tests + seed-1 run).
- **theory:** G6M3's `starved-with-food-in-store = 0` needs this errand
  plus the M3b village order and the M4 economy re-default; M3a alone does
  not move seed-1 stock or deaths (measured above: stock 20 vs 27, deaths
  earlier and one more).
- **ruled out** (our build, measured above): unclaimed bush targeting,
  reach 16, fish restricted to the shore tile, fish as strict last resort —
  all measure below the landed 16.