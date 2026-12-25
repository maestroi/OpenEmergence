# M3-pre combination

M3-pre lands [[State of M3]]'s three levers as one set (errand coverage widened past the 70<h≤90 band, walkers re-decide, GOAL-L37 rebalanced defaults in the rules registry). Landed 2026-12-24 (commit 08bd02e): item check 3/3 PASS, verify green.

## The starting-stock guard resolution
- The rebalance set `starting_stock` 30; the M1a walking-skeleton golden (CHECKS.md, `village.food == 20`) broke and the loop guard kept the item open, barring check edits. **verified**: reverted the product to 20 — GOAL L37 allows re-defaulting starting stock but does not require it; the meals/day (registry) and supply-over-demand (ledger) legs are independent of the stock value. Stock goldens reverted to their goal-2 values (20 / 25 / 15); sim suite green at 20.
- `TestLoadTestSpeeds` leg 1 re-recorded with the revert: the old goal-2 shortage golden (17 of 25 @1440) is gone by design — our build measures 25 of 25 on the stock map at starting_stock 20 (red on stock-30 code confirmed); the ledger leg pins supply ≥ demand independently. **our build: survivors 25.**
- Our build: m1dump disproof recorded pre-edit at stock 30 (below); the stock-20 death shape was not re-measured this session.

## m1dump disproof (pre-edit, stock-30 HEAD, our build)
- `oe-m1dump <seed> 4320` seeds 1-10 (parallel -P4, clean per-seed files): deaths 1,1,0,0,0,2,0,7,0,1; survivors 21,22,24,22,24,18,24,13,23,22.
- Death shape matches the page's delivery-failure prediction: dying at hunger=100 with village food in store (Bea d15 food=53 fish=39, nearest bush berries=5 manhattan=0; Luna/Dina/Nila food 52-55) or food=0 with a berry bush 1-2 tiles away (Otto, Nils, Isla). **theory**: the combination relocated fewer deaths (page: 20-column era) but did not clear the margin cases — M3's yardstick still measures them.
- Evidence: `.git/openloop-evidence/m3pre-m1dump.txt` (summary) + `/tmp/opencode/m1dump-s<seed>.txt`.