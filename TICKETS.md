# Tickets

User reports from the web UI. The lead files each open `- [ ]` ticket into PLAN.md, marks it `- [~]` with the increment ids, and `- [x]` once they are done and its check passes (or `- [x] wontfix: why`).

- [x] T1 · feature · normal · 2026-12-20 14:33 -> (T1) load-test knobs; (T1) load test at M6 speeds
  Load testing needs villager count and resource supply as knobs, so a model-speed test measures the model and not a shortage.
  
  Why: by the README's game rules the stock map yields at most ~96 food per dry day (20 bushes x 4 regrown berries = 80, plus 16 field tiles x 2 food per 288 dry ticks = 16), while each villager needs ~4.8 food a day (hunger +1/tick, 144/day, one meal -30). 25 villagers need ~120, so the stock map feeds about 20. Slower ticks give the model more time to answer but grow no more food per game day, so a load test with many villagers on the stock map can starve whatever the speed.
  
  1. `--villagers N` on serve and run (default stays 10).
  2. `--resource-scale F` on serve and run (default 1): multiplies every resource source on the map. Today: bush count and regrowth, and field tiles. When goal 4 adds wood, stone and fish, those scale with it too. The README states supply per game day against per-villager demand for every resource, as above for food.
  3. M6a (auto speed) gets a load-test check: first, with the stub, 25 villagers on the stock map and on a scaled map, recording which one keeps everyone supplied with no model delay; then fixed vs auto speed compared on the map that stays supplied.
  4. For goal 4 (record as a ruling until then): with births on, the population grows during a test, so the load test either turns births off or records population over time.

- [~] T2 · goal change · urgent · 2026-12-22 15:52 -> (T2) village-survives yardstick; (T2) jobs-and-births shown; (T2) honest README/CHANGELOG
  Release v0.4.0 with the village as it is; a village that grows becomes the next goal.
  
  This replaces the numbers in outcomes 1 and 2 of GOAL.md, and the places in ACCEPTANCE.md and the checks that repeat them:
  
  1. The village lasts: `openemergence run --seed 1 --ticks 4320 --metrics m.json` (stub, 30 game days) runs to the end with at least 15 of the 20 villagers alive and at least 1 house built. Deaths by starvation are allowed and are reported with their cause. The metrics columns stay as they are.
  2. Villagers choose their own work: in that same run every job is held by someone on some day. That the mix changes with need is shown in a test on two prepared villages, one with less than 2 days of food in the storehouse and one with more than 5: in the first, more villagers fish and farm.
  3. Births are shown in a test on a prepared village: a couple who know each other well enough, in a house with a free bed and enough food in the storehouse, have a child, and the feed line `X and Y have a child: Z` appears. The 30-day run does not need a birth.
  
  No longer part of this goal: nobody starves, 3 houses, a population of 25, a birth or a day with more than 5 days of food in the 30-day run. The blocked items about those (M1, M1e, M2b, M5b) are not needed any more. Do not work on the food balance in this goal; keep what was measured about it in the wiki, the next goal starts from it.
  
  Everything else in GOAL.md stays, including the release. The README and the CHANGELOG say honestly that the village usually shrinks over 30 days and that growing it comes next.
