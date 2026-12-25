# Tickets

User reports from the web UI. The lead files each open `- [ ]` ticket into PLAN.md, marks it `- [~]` with the increment ids, and `- [x]` once they are done and its check passes (or `- [x] wontfix: why`).

- [x] T1 · feature · normal · 2026-12-20 14:33 -> (T1) load-test knobs; (T1) load test at M6 speeds
  Load testing needs villager count and resource supply as knobs, so a model-speed test measures the model and not a shortage.
  
  Why: by the README's game rules the stock map yields at most ~96 food per dry day (20 bushes x 4 regrown berries = 80, plus 16 field tiles x 2 food per 288 dry ticks = 16), while each villager needs ~4.8 food a day (hunger +1/tick, 144/day, one meal -30). 25 villagers need ~120, so the stock map feeds about 20. Slower ticks give the model more time to answer but grow no more food per game day, so a load test with many villagers on the stock map can starve whatever the speed.
  
  1. `--villagers N` on serve and run (default stays 10).
  2. `--resource-scale F` on serve and run (default 1): multiplies every resource source on the map. Today: bush count and regrowth, and field tiles. When goal 4 adds wood, stone and fish, those scale with it too. The README states supply per game day against per-villager demand for every resource, as above for food.
  3. M6a (auto speed) gets a load-test check: first, with the stub, 25 villagers on the stock map and on a scaled map, recording which one keeps everyone supplied with no model delay; then fixed vs auto speed compared on the map that stays supplied.
  4. For goal 4 (record as a ruling until then): with births on, the population grows during a test, so the load test either turns births off or records population over time.

- [x] T2 · goal change · urgent · 2026-12-22 15:52 -> (T2) village-survives yardstick; (T2) jobs-and-births shown; (T2) honest README/CHANGELOG
  Release v0.4.0 with the village as it is; a village that grows becomes the next goal.
  
  This replaces the numbers in outcomes 1 and 2 of GOAL.md, and the places in ACCEPTANCE.md and the checks that repeat them:
  
  1. The village lasts: `openemergence run --seed 1 --ticks 4320 --metrics m.json` (stub, 30 game days) runs to the end with at least 15 of the 20 villagers alive and at least 1 house built. Deaths by starvation are allowed and are reported with their cause. The metrics columns stay as they are.
  2. Villagers choose their own work: in that same run every job is held by someone on some day. That the mix changes with need is shown in a test on two prepared villages, one with less than 2 days of food in the storehouse and one with more than 5: in the first, more villagers fish and farm.
  3. Births are shown in a test on a prepared village: a couple who know each other well enough, in a house with a free bed and enough food in the storehouse, have a child, and the feed line `X and Y have a child: Z` appears. The 30-day run does not need a birth.
  
  No longer part of this goal: nobody starves, 3 houses, a population of 25, a birth or a day with more than 5 days of food in the 30-day run. The blocked items about those (M1, M1e, M2b, M5b) are not needed any more. Do not work on the food balance in this goal; keep what was measured about it in the wiki, the next goal starts from it.
  
  Everything else in GOAL.md stays, including the release. The README and the CHANGELOG say honestly that the village usually shrinks over 30 days and that growing it comes next.

- [x] T3 · goal change · urgent · 2026-12-24 15:29 -> (T3) merge main jobs system [landed]; (T3a) thriving default; (T3b) old save under its saved rules; (T3c) job focus line; (T3) births cap + admin controls
  Goal 6 continues from the jobs system that is now on main (pull request 12): villagers choose a job for the day and an evening, and the game carries it out.
  
  This replaces how the village gets there, not what a person should see:
  
  1. Bring main into this goal's branch first. Where the two differ in how villagers find food and choose work, main's jobs system wins. This goal keeps its own `sweep` command, the "what comes first and why" line in the panel and the list, and the phone and pause fixes.
  2. The jobs system becomes the default: a new world started without a rules file lives by the values in `rules/thriving.json`. A world saved before this change still loads and goes on under the rules it was saved with. A recording made before it may need the release it was made with; the README says so.
  3. The order of needs for villagers without a model is the jobs system's: the body first (eat, sleep), then the chosen work. The panel line says that in the same words as before, with the job: `farmer: harvesting the field, food for 3 days in store`. Milestones and items about the old order (store under 2 days, finish the open site first) and about tuning the old way of choosing are not needed any more.
  4. Outcomes 2 to 5 stay as they are. Outcome 6 keeps its population numbers for day 90, 180 and 365. Its births count only while the village is below its population limit: a full village has no births, and old age is not part of this goal.
  5. Recordings and promises of earlier goals that describe the old way of choosing (state hashes, "at least 15 of 20 alive on seed 1", when a villager is asked) are replaced by this goal's outcomes. Every other promise of earlier goals stays.
  6. The admin controls are behind the Admin button. A person opens the panel first, and then every control works as before, on the desktop and on the phone.
  
  What was measured, and what is still open, is in docs/GOAL-6-SIMULATION-REVIEW.md and docs/GOAL-6-PROPOSAL.md. They are background, not extra work for this goal: old age, technology, trades and taxes are later goals.
  follow-up by the reporter: About item 6 (small, not urgent): the page now opens with the admin panel open on the desktop (65e1f37). It should start closed on the desktop and on the phone, as on main; a person opens it with the Admin button. An older check that uses the admin controls (checks/G5M2b.sh) clicks the Admin button first, as a person does. Take this along with the item about the admin controls.

- [x] T4 · bug · normal · 2026-12-24 18:11 -> (T4) reproduce; (T4) fix; (T4) [ux] re-check
  A recorded village without a model does not replay exactly.
  
  Seen with release 0.5.4:
  `openemergence run --seed 1 --ticks 1440 --save world.json`, then `openemergence replay world.json` answers `tick 251 differs`. Seed 2 differs at tick 221, seed 3 at tick 261. A rules file with only eat_relief 40 differs at ticks 370, 388 and 551; one with only carry_cap 5 at 251, 221 and 261. With `rules/thriving.json` the same three seeds answer `replay ok`.
  
  Expected: `replay` answers `replay ok` for every world saved by this version with `run --save`, whatever its rules and seed, for a day, four days and 30 days. GOAL.md promises that replay stays exact.
  
  Done when a check records and replays seeds 1-3 at 300, 1440 and 4320 ticks under: the default rules, `rules/thriving.json`, the standard rules of 0.5.4 (shifts 0), eat_relief 40 and carry_cap 5, and every one answers `replay ok`. A test that covers replay keeps the settings it had on main (eat_relief 50 in TestRulesFileReplays); changing the settings until it passes does not count.

- [x] T5 · goal change · normal · 2026-12-24 22:32 -> (T5) outcome 5/6/7 items deleted from the ladder (done, lead); (T5) M9 death-report ordinary test; (T5) M10 README scope sentence; (T5) M3+M4+M5 merged onto one sweep table
  Goal 6 gets smaller, so 0.6.0 ships sooner. The next goals (layout, then villagers' own stats) change the balance again, so long proofs of today's balance are not worth their time.
  
  Dropped from this goal, with their milestones, checks and play tests:
  1. Outcome 5 ("not tuned to those maps", seeds 11-20).
  2. Outcome 6 ("the village keeps going": day 90, 180 and 365), all three steps. "Done means" no longer runs it before the release.
  3. Outcome 7 ("it can still go wrong", `--resource-scale 0.5`) and the scarcity play test. The `--resource-scale` option itself keeps working. The day-by-day report still says for each death what the villager was doing, how far it was from food and how much food was in store; an ordinary test is enough for that.
  
  Everything else stays as it is: exact replay (T4), `sweep` (outcome 1), outcomes 2, 3 and 4 on seeds 1-10, outcome 8, the docs and the 0.6.0 release. The README says plainly that the default rules were measured on seeds 1-10 for 30 game days, and not longer or on other maps.
  
  Outcomes 2, 3 and 4 are all read from the same `sweep --seeds 1-10 --ticks 4320` table. When the default rules already meet them, one run of that table proves all three and nothing needs building for them.

- [~] T6 · goal change · normal · 2026-12-25 12:29 -> (T6) rules carry the new numbers; M1/M3/M7/M10 items rewritten to the lighter targets; G7M2.sh/G7M5.sh retired in CHECKS.md; ACCEPTANCE.md updated
  Goal 7 gets lighter balance targets: build the features first. All numbers of the game are balanced together in a later goal, so tuning for exact targets now is lost time. Every important number of the quarry pit, the town, the workshop and the tools is a rule in the registry, so that it can be changed later without code.
  
  These outcomes change; everything else in GOAL.md stays:
  - Outcome 1 becomes: `run --seed N --ticks 17280` ends as a stone village or a town for the seeds 512, 612, 621 and 650, and on seeds 1-3 stone still comes into the store between day 100 and day 150, after the loose rocks are gone. It no longer covers seeds 1-10 or day 200, and a day without new stone is fine.
  - Outcome 2 becomes: at least 3 of the seeds 1-5 are a town within 200 days, on the default map of 64 only. No village is a town before it was a stone village.
  - Outcome 3 (tools help) stays as it is.
  - Outcome 4 (tools are worth making) is dropped, with its milestone and check. Whether tools pay for themselves belongs to the later balance goal.
  - Outcome 6 becomes: on seeds 1-5 nobody dies of hunger by day 120 with `town` 1 in a village where nobody does with `town` 0. The comparison of the number of people is dropped.
  
  "Done means" follows: CI runs outcomes 3, 5, 7 and 9, and outcome 1 on two of the four seeds.
  
  Outcomes 1, 2 and 6 can be read from the same runs: play each village once and check all of them on its metrics.
  
  Two pull requests have been merged into main since this goal began: seasons and old age (the rule `years`, 1 in new worlds) and a fix for loading saves. Nothing has to be built for them in this goal.
