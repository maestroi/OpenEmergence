# Tickets

User reports from the web UI. The lead files each open `- [ ]` ticket into PLAN.md, marks it `- [~]` with the increment ids, and `- [x]` once they are done and its check passes (or `- [x] wontfix: why`).

- [x] T1 · feature · normal · 2026-12-20 14:33 -> (T1) load-test knobs; (T1) load test at M6 speeds
  Load testing needs villager count and resource supply as knobs, so a model-speed test measures the model and not a shortage.
  
  Why: by the README's game rules the stock map yields at most ~96 food per dry day (20 bushes x 4 regrown berries = 80, plus 16 field tiles x 2 food per 288 dry ticks = 16), while each villager needs ~4.8 food a day (hunger +1/tick, 144/day, one meal -30). 25 villagers need ~120, so the stock map feeds about 20. Slower ticks give the model more time to answer but grow no more food per game day, so a load test with many villagers on the stock map can starve whatever the speed.
  
  1. `--villagers N` on serve and run (default stays 10).
  2. `--resource-scale F` on serve and run (default 1): multiplies every resource source on the map. Today: bush count and regrowth, and field tiles. When goal 4 adds wood, stone and fish, those scale with it too. The README states supply per game day against per-villager demand for every resource, as above for food.
  3. M6a (auto speed) gets a load-test check: first, with the stub, 25 villagers on the stock map and on a scaled map, recording which one keeps everyone supplied with no model delay; then fixed vs auto speed compared on the map that stays supplied.
  4. For goal 4 (record as a ruling until then): with births on, the population grows during a test, so the load test either turns births off or records population over time.
