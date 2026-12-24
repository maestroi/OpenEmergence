# Proposal: a thriving village

The evidence is in [GOAL-6-SIMULATION-REVIEW.md](GOAL-6-SIMULATION-REVIEW.md); "review 5.3" below means section 5.3 there. `GOAL.md`, `PLAN.md` and `checks/` have not changed.

## Status: the core is built, and off by default

The same pull request now contains the core of this plan. `openemergence serve --rules rules/thriving.json` switches it on. Without that file every old save and recording stays exactly the same.

| Milestone | Status |
|---|---|
| M1 Measure | Only the speed-up: ticks run 8 times faster. New `sweep` columns and time-use metrics are open |
| M2 Body, M3 Shifts | Built |
| M4 Choices | Built, for the built-in brain and for a model |
| M5 Balance and switch | The numbers are in `rules/thriving.json`. Making them the default is open: it replaces old recordings, so it needs a decision |
| M6 Small model | `serve` asks villagers in parallel. `run` still asks one at a time, and there is no benchmark tool |
| M7 Households | Built. One rule, `shifts`, switches on both shifts and households |
| M8 Generations | Open. Nobody ages, and the limit stays at 60 people |

Results of the real game with the built-in brain:

| # | Outcome | Result |
|---|---|---|
| 1 | People survive | 200 villages, 30 days: none of 4,000 founders died |
| 2 | Surplus | 2.9 days of food on day 30 |
| 3 | Growth | 44.6 people and 12.6 houses on average; births in 199 of 200 villages |
| 4 | It lasts | 40 villages, 100 days: all reach the limit of 60 people |
| 5 | Recovery | Store and crops lost on day 15: all 40 villages are back at their old size by day 45 |
| 6 | Choices matter | Random choices end with 65% of the people |
| 7 | Affordable | 2.3 choices per adult per day. v0.5.2 made about 8 requests |
| 8 | A small model | **Not met.** Four villages, 30 days: 29.5 people on average, 68% of the built-in brain (goal: 90%). All four have births, and 1 of 80 founders died |
| 9 | Old promises | Save, resume and exact replay work with shifts on |

Qwen 3.5 9B beside the other choosers, on the same four villages (seeds 101–104, 30 days):

| Chooser | People, mean (worst) | Deaths | Births | Houses |
|---|---|---|---|---|
| Built-in brain | 43.5 (34) | 0 | 94 | 50 |
| Qwen, played behind `serve` | 29.5 (23) | 1 | 39 | 34 |
| Random | 28.5 (27) | 0 | 34 | 30 |

Qwen's villages live and grow, but no faster than with random choices. Their first child came on day 9 to 15. Four villages are too few to rank Qwen and random, and the evening text was tuned on evenings from these same villages. The next step for M6 is to find out what delays its couples and houses.

**What building it taught:**

- **Villagers who are asked together must know about each other.** Behind `serve` everybody is asked at 06:00, and each saw a village where nobody had chosen yet. With Qwen, ten people became builders at once. A question now counts what the others who are still thinking will probably do.
- **A prompt must not promise what the game does not do.** It called an evening of rest "recover", so tired villagers went home alone. In fact only the night restores energy. With that fact in the prompt, company rose from 51% to 81% among Qwen's villagers without a partner (160 recorded evenings).
- **Better fishing frees people.** With two fish per catch (new rule `catch_fish`), 10 to 12 of 20 people can feed the village. Harvests of 5 instead of 3 added nothing. When there is food for two days, spare hands now gather wood and stone.
- **There is not enough other work yet.** 65% of adults still work on food at noon, because houses are the only thing to build. Researchers, tools and clothing are the next use for those hands (review 10).

The text below is the original plan. Where it differs, the table above is right. Its rules `households`, `life_days`, `berry_relief`, `fish_relief` and `crop_relief`, and the save field `rev`, do not exist.

## First decision: how this fits with the running goal 6

The loop is already working on a goal 6, "a village that grows", in draft PR #10. It has the same aim and a different route: better survival rules and richer food on the old decision engine.

| 30 days, seeds 101–125 | PR #10 as of 24 December | Shift prototype with a similar food economy |
|---|---|---|
| Alive, mean (worst) | 21.1 (17) | 35.7 (27) |
| Deaths in 25 villages | 24 | 2 |
| Villages with a birth | 15 | 25 |

The prototype also had the birth, evening and housing changes proposed here, so the difference is not from shifts alone.

**Recommendation:** let PR #10 finish what is useful on any engine: `sweep` (its M1), the "what comes first" panel (M2) and the survival order (M3a), which are in place or nearly so. Then stop before its M3b to M7. Those milestones tune the engine that this proposal replaces. This proposal then becomes the next goal.

It is therefore written as **goal 7**: its checks are named `checks/G7M1.sh` and so on, because `G6M1` to `G6M10` exist in PR #10. The file keeps the name from the original request. It assumes PR #10 is merged, including its `sweep` command and its food values.

## The goal in one paragraph

Villagers choose what to work as, and the game carries that work out until it is done. The village then produces more food than it eats, builds homes, forms families and grows. It recovers from a disaster, and it does so with the built-in brain and with a small local model.

## What success looks like

Tune on seeds 1–20. Judge on seeds 101–140, and outcome 1 on seeds 1001–1200. Never tune on those. Large numbers matter: about one village in a hundred has a bad spell, so 40 seeds can look perfect or poor by chance.

| # | Outcome | Measured by |
|---|---|---|
| 1 | **People survive.** 200 seeds from 1001, 30 days: deaths at most 2% of founders, and 95% of villages never below 18 people | `sweep` |
| 2 | **There is a surplus.** Mean reserve on days 15–30 at least 1.5 days | `sweep` |
| 3 | **The village grows.** Mean of at least 25 people and 4 houses on day 30; a birth in 90% of villages | `sweep` |
| 4 | **It lasts.** 40 seeds, 100 days: 90% of villages never below 18 people, and all end with at least 20 | `sweep` |
| 5 | **It recovers.** Store and crops lost on day 15: all villages together keep at least 80% of their people to day 20, and at least 90% of villages are back at their old size by day 45 | `sweep` |
| 6 | **Choices matter.** With random choices, the same villages do clearly worse | Go test |
| 7 | **It stays affordable.** At most 3 model requests per adult per day | `sweep` |
| 8 | **A small model can live here.** Qwen 3.5 9B keeps at least 90% of the built-in brain's population after 30 days, 4 seeds | Run by a person |
| 9 | **Old promises hold.** Save, resume and exact replay work with shifts on | Go tests, checks |

The prototype reached outcomes 1 to 7 with its built-in chooser and PR #10's food values. Outcome 8 is open: with a corrected prompt Qwen lost 1 of 80 people in 10 days, but had no births (review 4.4).

## Order of work and why

| Milestone | Result | Depends on |
|---|---|---|
| M1 Measure | Fast sweeps and the numbers to judge by | – |
| M2 Body | People eat, sleep and wake sensibly | M1 |
| M3 Shifts | Work continues until it is done | M2 |
| M4 Choices | The built-in brain and the model choose shifts | M3 |
| M5 Balance and switch | Shifts become the default | M4 |
| M6 Small model | Qwen runs in parallel, with a benchmark | M4 |
| M7 Households | Couples, homes, families | M5 |
| M8 Generations | Ageing, off by default | M7 |

**M1 to M5 are the core.** If the goal must be cut, cut M8 first, then M6.

## Rulings

1. **Everything new sits behind the rule `shifts`, default 0, until M5.** With 0, every old recording must stay byte-identical. That is the safety check for each step of M2 to M4.
2. **One place for numbers.** New numbers are rules in `internal/sim/rules.go`, with limits. No new `OE_*` variables.
3. **The engine never assigns work.** It carries out a choice, or reports that the work ran out.
4. **No check calls a real model.** Use `checks/g5fake.py`. The Qwen benchmark is a tool that a person runs.
5. **New random streams are separate.** They never draw from the landscape stream.
6. **New state goes into the save, the state hash and `LoadSave`** in the same increment that adds it.
7. **Old recordings are replaced only in M5,** each named in the commit.
8. **Do not repeat these dead ends:** raising only the food value, sending hungry people to the store without shifts, sustained work without shifts, larger loads, larger harvests.

## Facts for the implementer

Times are ticks of 10 minutes; a day is 144 ticks. Tick 36 is 06:00.

### New rules

| Rule | Default | Limits | Meaning |
|---|---|---|---|
| `shifts` | 0, then 1 in M5 | 0–1 | Shifts and body care on |
| `evening_at` | 102 | 60–131 | Tick of the day when the evening starts (17:00) |
| `material_share` | 40 | 10–90 | Most of the store, in percent, that wood and stone may fill |
| `child_days` | 4, then 12 in M5 | 1–60 | Length of childhood |
| `birth_gap_days` | 3, then 10 in M5 | 1–60 | Days between births |
| `birth_reserve` | 0, then 20 in M5 | 0–100 | Food reserve needed for a birth, in tenths of a day |
| `households` | 0, then 1 in M7 | 0–1 | Couples and homes |
| `life_days` | 0 | 0–1000 | Average life; 0 means nobody ages |

M5 also changes `storehouse_cap` from 100 to 300. **The food values of PR #10 stay** (`eat_relief` 50, `harvest_food` 3): in the prototype, 200 villages with these two values lost 4 of 4,000 founders in 30 days. Should PR #10 not be merged, use `eat_relief` 40; that lost 19.

**Food reserve in tenths of a day** = `10 × (food + fish) × eat_relief / (people × 144)`.

### Body care, before any work

1. **Awake and hungry:** at hunger 60 (40 between 20:00 and 22:00, 85 at night), eat until hunger is below `eat_relief`. Use carried food first, then the store when standing next to it. Full hands do not matter.
2. **Nothing to eat here:** walk to the store if it holds food, otherwise pick berries.
3. **Asleep:** wake at hunger 90 when food is carried or stored. Otherwise sleep until 06:00, or until energy 70 after a daytime nap.
4. **Tired:** sleep at night or below energy 15. At night, walk home first.
5. **Children** follow the same rules, including fetching food from the store.

### Shifts

A shift is one of `farmer`, `forager`, `fisher`, `woodcutter`, `quarrier`, `builder`, and in the evening `company` or `rest`. Each tick, after body care, it does the first thing that fits:

| Shift | Steps |
|---|---|
| Farmer | Deliver when there is no room for a harvest → harvest here → plant here → walk to the nearest free ripe tile, then the nearest free bare tile → deliver |
| Forager | Deliver when full → pick beside a bush → walk to the nearest free bush with at least 5 berries, then 3, then 1 |
| Fisher | Deliver when full → fish at the shore → walk to the shore |
| Woodcutter, quarrier | Deliver at 8 units → work beside a tree or rock → walk to the nearest free one |
| Builder | Work on the open site: bring what it needs from the store, else gather it, then build. Without a site: gather materials for what the village lacks and propose it |
| Company | Go home, or to the store, and talk to someone within 3 tiles every 6 ticks |
| Rest | Go home and recover; talk to housemates within 3 tiles every 12 ticks |

- **Free** means that no other living villager is walking to that tile.
- **After an interruption** the shift continues. Eating or sleeping never ends it.
- **When there is nothing left to do,** the villager asks for a new choice, at most once every 24 ticks, and picks berries until the answer arrives.
- **A haul** moves food first, and materials only up to `material_share`. Materials that do not fit are put down and lost; kept in the hands, they would block all other work.

### Choices

- **When:** once each morning at 06:00 plus `id mod 8` ticks, once each evening at `evening_at` plus the same, and when work runs out.
- **Answer:** `{"do": "<one of the listed options>", "why": "<under 10 words>"}`.
- **Prompt:** at most 450 tokens. It holds the villager's nature, needs and last work, the reserve in days with a word for it, stocks, field, open site, what the village lacks, how many people each job can use now and how many already do it, and friends. **Building and materials read "can wait" while the reserve is below 0.8 days,** and fishing then reads "hands missing" (review 4.4).
- **Evening prompt:** says what each choice leads to: talking makes friends, two close friends become a couple, share a home and can have children. It names the partner, or the closest person and their points out of 50. It says whether work is needed tonight, from the reserve.
- **Invalid or late answer:** use the built-in choice and count it as `fallback`.

### What the village lacks

The first that applies, when no site is open:

1. a farm plot, when possible food supply is below 1.3 times the need;
2. a storehouse, when the room is below 3 days of need and there are fewer than 1 + people ÷ 12;
3. a house, when adults sleep outside or, with `households`, when a couple has no home of its own;
4. a farm plot, when possible supply is below 1.6 times the need.

This is information for villagers. A villager still proposes the building.

### Food values

`berry_relief`, `fish_relief` and `crop_relief` start equal to `eat_relief`, and `catch_fish` starts at 1. Technology raises them in a later goal; see "After this goal".

## The plan

Copy these items into `PLAN.md` when the goal starts, and each check unchanged into `CHECKS.md`. One item is one increment. Write the named test first and see it fail.

### M1 Measure

- [ ] [checks] Write `checks/G7M1.sh` to `checks/G7M8.sh`, one per milestone, each testing that milestone's "Done when" line below without a real model; all eight fail on the current tree for the missing feature, not for a script error (check: for m in 1 2 3 4 5 6 7 8; do sh -n checks/G7M$m.sh || exit 1; done)
- [ ] [code] Make the building-site scan and path finding faster without changing a result: `TestTickHashesUnchanged` compares the state hash of seeds 1 to 3 at tick 1440 with values recorded before the change (check: go test ./internal/llm -run 'TestTickHashesUnchanged$' -count=1 -v | grep -q -- '--- PASS: TestTickHashesUnchanged')
- [ ] [code] Count per villager and day what each tick was spent on: idle, walk, work, eat, talk, sleep, nap; `TestTimeUseAddsUp` proves the counts add up to 144 for everyone alive all day; the counters stay out of the state hash (check: go test ./internal/sim -run 'TestTimeUseAddsUp$' -count=1 -v | grep -q -- '--- PASS: TestTimeUseAddsUp')
- [ ] [code] Add to every `--metrics` day row: `time_use`, `food_by_source`, `refusals`, `hungry_ticks`, `reserve_days`; existing keys stay as they are (check: go test ./cmd/openemergence -run 'TestMetricsDayRowTimeUse$' -count=1 -v | grep -q -- '--- PASS: TestMetricsDayRowTimeUse')
- [ ] [code] Extend PR #10's `sweep` table and CSV with the columns `alive_mean`, `never_below_18`, `villages_with_birth`, `reserve_days` and `choices_per_adult_day`, keeping its present columns and its `--vary`, `--seeds` and `--out` flags (check: go test ./cmd/openemergence -run 'TestSweepThrivingColumns$' -count=1 -v | grep -q -- '--- PASS: TestSweepThrivingColumns')

Done when: 20 seeds of 30 days finish within 60 seconds on the reference machine, and seed 1 still ends on its recorded hash.

### M2 Body

- [ ] [code] Add the rules `shifts`, `evening_at` and `material_share`; nothing reads them yet, and old recordings are unchanged (check: go test ./internal/sim -run 'TestShiftRules$' -count=1 -v | grep -q -- '--- PASS: TestShiftRules')
- [ ] [code] With `shifts` 1, eat until full from carried food, or at the store with full hands (check: go test ./internal/sim -run 'TestMealUntilFull$' -count=1 -v | grep -q -- '--- PASS: TestMealUntilFull')
- [ ] [code] With `shifts` 1, a hungry villager walks to the store when it holds food, otherwise to a bush; a meal interrupts work and does not end it (check: go test ./internal/sim -run 'TestHungryFindsFood$' -count=1 -v | grep -q -- '--- PASS: TestHungryFindsFood')
- [ ] [code] With `shifts` 1, a sleeper wakes at hunger 90 when food is carried or stored, and a daytime nap lasts until energy 70 (check: go test ./internal/sim -run 'TestSleeperWakesToEat$' -count=1 -v | grep -q -- '--- PASS: TestSleeperWakesToEat')
- [ ] [code] With `shifts` 1, a child fetches its own food from the store (check: go test ./internal/sim -run 'TestChildFetchesFood$' -count=1 -v | grep -q -- '--- PASS: TestChildFetchesFood')

Done when: these tests pass, and with `shifts` 0 seed 1 still ends on its recorded hash.

### M3 Shifts

- [ ] [code] Store a villager's shift, its reason, target and interruption in the save and the state hash, only when `shifts` is 1; a saved and loaded world continues with identical hashes for 288 ticks (check: go test ./internal/sim -run 'TestShiftSaveRoundTrip$' -count=1 -v | grep -q -- '--- PASS: TestShiftSaveRoundTrip')
- [ ] [code] Reserve targets: two villagers never walk to the same tile, and a dead villager's target is free again (check: go test ./internal/sim -run 'TestTargetsAreReserved$' -count=1 -v | grep -q -- '--- PASS: TestTargetsAreReserved')
- [ ] [code] Add the shared haul step: deliver food first, then materials up to `material_share`, and put down materials that do not fit (check: go test ./internal/sim -run 'TestHaulFoodFirst$' -count=1 -v | grep -q -- '--- PASS: TestHaulFoodFirst')
- [ ] [code] Add the farmer shift: one farmer harvests, replants and delivers a ripe 4 by 4 field in one day without a second choice (check: go test ./internal/sim -run 'TestShiftFarmer$' -count=1 -v | grep -q -- '--- PASS: TestShiftFarmer')
- [ ] [code] Add the forager and fisher shifts, each delivering at least one full load in a day (check: go test ./internal/sim -run 'TestShiftForagerFisher$' -count=1 -v | grep -q -- '--- PASS: TestShiftForagerFisher')
- [ ] [code] Add the woodcutter and quarrier shifts, each delivering 8 units and starting again (check: go test ./internal/sim -run 'TestShiftMaterials$' -count=1 -v | grep -q -- '--- PASS: TestShiftMaterials')
- [ ] [code] Add the builder shift on an open site: bring materials, then build until finished (check: go test ./internal/sim -run 'TestShiftBuilderSite$' -count=1 -v | grep -q -- '--- PASS: TestShiftBuilderSite')
- [ ] [code] Add what the village lacks, and let a builder without a site gather for it and propose it (check: go test ./internal/sim -run 'TestShiftBuilderProposes$' -count=1 -v | grep -q -- '--- PASS: TestShiftBuilderProposes')
- [ ] [code] Resume after interruptions: a farmer who eats, naps and sleeps continues the same shift on the same day (check: go test ./internal/sim -run 'TestShiftResumes$' -count=1 -v | grep -q -- '--- PASS: TestShiftResumes')

Done when: with fixed shifts for 20 villagers (4 farmers, 8 foragers, 4 fishers, 2 builders, 1 woodcutter, 1 quarrier), at most 5 of 100 people die in 10 days on seeds 1 to 5. The prototype lost 1.

### M4 Choices

- [ ] [code] Add the chooser interface with its compact view, and ask in the morning, in the evening and when work runs out, spread over 8 ticks (check: go test ./internal/sim -run 'TestChoiceTimes$' -count=1 -v | grep -q -- '--- PASS: TestChoiceTimes')
- [ ] [code] Give the built-in brain a choice by need: count wanted workers per job from the reserve, field and sites, subtract those already there, and add a small personal preference (check: go test ./internal/llm -run 'TestStubChoosesByNeed$' -count=1 -v | grep -q -- '--- PASS: TestStubChoosesByNeed')
- [ ] [code] Add the evening: company or rest, and work only when the reserve is below 0.3 days (check: go test ./internal/llm -run 'TestStubEvening$' -count=1 -v | grep -q -- '--- PASS: TestStubEvening')
- [ ] [code] Let people who rest at home chat with housemates at half the pace of company (check: go test ./internal/sim -run 'TestRestAtHomeChats$' -count=1 -v | grep -q -- '--- PASS: TestRestAtHomeChats')
- [ ] [code] Let the model choose: compact prompt, strict answer check, built-in choice as a counted fallback; the test measures a prompt of at most 1800 characters (check: go test ./internal/llm -run 'TestModelChoice$' -count=1 -v | grep -q -- '--- PASS: TestModelChoice')
- [ ] [code] Write the evening prompt as described under Choices: with an empty store it says that work helps tonight, with food for a day it says that nobody needs it, and it names the partner or the closest person (check: go test ./internal/llm -run 'TestEveningPrompt$' -count=1 -v | grep -q -- '--- PASS: TestEveningPrompt')
- [ ] [code] Record choices so that a model run and a built-in run with shifts replay exactly; add `rev` 2 to new saves, load a save without `rev`, and refuse to replay its recording with a clear message (check: go test ./cmd/openemergence -run 'TestShiftReplay$' -count=1 -v | grep -q -- '--- PASS: TestShiftReplay')
- [ ] [code] Prove that choices matter: over 20 seeds and 30 days, random choices end with at most 75% of the people of the built-in choice (check: go test ./internal/llm -run 'TestRandomChoicesDoWorse$' -count=1 -v | grep -q -- '--- PASS: TestRandomChoicesDoWorse')
- [ ] [ux] Show each villager's shift and its reason in the list and the panel, and the reserve in days in the village panel

Done when: with `shifts` 1 and stock numbers, seeds 1 to 20 have at most 20 deaths in 30 days.

### M5 Balance and switch

Change one number at a time and record the 20-seed result of each step in `NOTES.md`.

- [ ] [code] Add the rules `child_days`, `birth_gap_days` and `birth_reserve`; their defaults equal today's behaviour (check: go test ./internal/sim -run 'TestBirthRules$' -count=1 -v | grep -q -- '--- PASS: TestBirthRules')
- [ ] [code] Add a disaster for testing to `sweep`, `--shock DAY`: at 06:40 the store loses all food and every crop is lost; the CSV gains the population before it, and 5 and 30 days after (check: go test ./cmd/openemergence -run 'TestSweepShock$' -count=1 -v | grep -q -- '--- PASS: TestSweepShock')
- [ ] [code] Give each food its own value: rules `berry_relief`, `fish_relief`, `crop_relief` and `catch_fish`, with defaults that change nothing today; eat the most filling food that is not wasted, and count reserves in hunger points (check: go test ./internal/sim -run 'TestFoodValues$' -count=1 -v | grep -q -- '--- PASS: TestFoodValues')
- [ ] [code] Commit the candidate numbers as `checks/fixtures/thriving-rules.json` and record the results of seeds 1 to 20; adjust only on these seeds (check: go test ./cmd/openemergence -run 'TestThrivingRulesFileLoads$' -count=1 -v | grep -q -- '--- PASS: TestThrivingRulesFileLoads')
- [ ] [code] Make the candidate the default: `shifts` 1, `storehouse_cap` 300, `child_days` 12, `birth_gap_days` 10, `birth_reserve` 20; replace the old recordings (seed-1 hashes, `TestHouseFinishesByDay20InStockRun`, `TestJobsByNeed`, `TestBirths`, `TestVillageAskBudget`, `TestVillageWorld`, the M5 field recordings, `checks/G4M1.sh`), each named in the commit with its reason (check: ./verify.sh && sh checks/G7M5.sh)
- [ ] [code] Remove the old single-step driver, `SustainAllows` and the knobs only it used, once the default has changed (check: ./verify.sh && ! grep -rq 'SustainAllows' internal cmd && sh checks/G7M5.sh)

Done when: outcomes 1, 2, 4, 5 and 7 hold. Without households, the prototype kept 196 of 200 villages at 18 people or more.

### M6 Small model

- [ ] [code] Let headless `run`, `compare` and `sweep` ask all of a tick's choices in parallel, up to `--llm-parallel`, and apply answers in villager order; against a fake server with random delays, two runs end on the same hash (check: go test ./cmd/openemergence -run 'TestParallelChoicesDeterministic$' -count=1 -v | grep -q -- '--- PASS: TestParallelChoicesDeterministic')
- [ ] [code] Add to `--metrics`: requests, fallbacks, prompt and output tokens per adult per day, median and 95th percentile wait (check: go test ./cmd/openemergence -run 'TestModelMetrics$' -count=1 -v | grep -q -- '--- PASS: TestModelMetrics')
- [ ] [code] Add `tools/oe-bench`: it plays given seeds against a given endpoint at 8, 16, 24 and 48 requests at once and prints one table with survival, births, houses, choices per job, requests/s, waits, tokens/s and, when `nvidia-smi` exists, GPU load; its own test uses the fake server (check: sh tools/oe-bench --self-test)
- [ ] [ux] A person runs `tools/oe-bench` with Qwen 3.5 9B on the reference machine and adds the table to the wiki; when all villagers choose alike, adjust the prompt before any game number

Done when: the parallel and metrics tests pass. Outcome 8 is confirmed by the person's run.

### M7 Households

- [ ] [code] Store partner and parents in the save and hash, and form couples at the day's turn: two unattached adults, not close kin, 50 points both ways, warmest pair first (check: go test ./internal/sim -run 'TestCouplesForm$' -count=1 -v | grep -q -- '--- PASS: TestCouplesForm')
- [ ] [code] Give each pair of people a fixed warmth from the seed: a talk changes their score by -2, 2, 4 or 7 (check: go test ./internal/sim -run 'TestPairWarmth$' -count=1 -v | grep -q -- '--- PASS: TestPairWarmth')
- [ ] [code] Let unattached adults spend the evening at the store and talk first to other unattached adults who are not kin; couples spend two evenings of three at home (check: go test ./internal/sim -run 'TestCourtship$' -count=1 -v | grep -q -- '--- PASS: TestCourtship')
- [ ] [code] Assign homes by household each day: a couple gets a house without another couple, children live with their parents, lodgers use other houses first, and beds of the dead are free again (check: go test ./internal/sim -run 'TestHomesByHousehold$' -count=1 -v | grep -q -- '--- PASS: TestHomesByHousehold')
- [ ] [code] Let the village lack a house when a couple has none of its own or its house is full (check: go test ./internal/sim -run 'TestHousingNeed$' -count=1 -v | grep -q -- '--- PASS: TestHousingNeed')
- [ ] [code] Tie births to the couple, with room, reserve and `birth_gap_days`; set `households` to 1 by default (check: go test ./internal/sim -run 'TestBirthsByCouple$' -count=1 -v | grep -q -- '--- PASS: TestBirthsByCouple')
- [ ] [ux] Show partner, parents, children and home in the villager panel, and new couples in the feed

Done when: outcome 3 holds, and outcomes 1, 2, 4 and 5 still hold.

### M8 Generations

- [ ] [code] Report generations in `sweep`: share of adults who ever had a partner, children per couple, and share of adults by age group (check: go test ./cmd/openemergence -run 'TestSweepGenerations$' -count=1 -v | grep -q -- '--- PASS: TestSweepGenerations')
- [ ] [code] Give founders an age of 12 to 41 days from the seed, and show ages in the panel (check: go test ./internal/sim -run 'TestFounderAges$' -count=1 -v | grep -q -- '--- PASS: TestFounderAges')
- [ ] [code] Add `life_days`, default 0: with a value, people die of age within a sixth of it, have no children after two thirds of it, and their belongings go to the household (check: go test ./internal/sim -run 'TestOldAge$' -count=1 -v | grep -q -- '--- PASS: TestOldAge')
- [ ] [code] Replace the fixed limit of 60 people with the rule `population_cap`, default 100 (check: go test ./internal/sim -run 'TestPopulationCapRule$' -count=1 -v | grep -q -- '--- PASS: TestPopulationCapRule')

Done when: with `life_days` 120, 12 seeds of 200 days end with at least 20 people each. **Keep the default at 0** unless the mean population over days 150–200 also falls by no more than 10%. The prototype missed this with PR #10's food values (worst village 4), and met only the first part with food value 40.

## Changes to earlier promises

| Earlier promise | Change | Where |
|---|---|---|
| Seed-1 state hashes of goals 1 to 6 | Replaced once, when shifts become the default | M5 |
| Goal 4: at least 15 of 20 alive after 30 days, seed 1 | Replaced by outcome 1 on 200 seeds | M5 |
| Goal 4: at most 10 asks per villager per day | Tightened to 3 per adult | M5 |
| A child grows up after 4 days, one birth per house every 3 days | 12 days, and 10 days per couple | M5, M7 |
| Any old recording can be replayed | Recordings from before `rev` 2 need the old release; saves still load | M4 |

## After this goal

Each is a goal of its own, in this order. Sections 5.6 and 10 of the review explain the numbers.

1. **Technology that gives time back.** Researchers learn better farming, nets, bread and paths. Each step raises one of the food values or speeds, so fewer people are needed for food. Target: 10 of 20 adults can feed the village; the prototype got there with better food (19.1 of 20 alive) and, separately, with faster walking (19.9).
2. **Trades and goods.** Carpenter, tailor, cook and toolmaker. Clothing and tools give people a reason to work beyond food.
3. **Generations and character.** Ageing by default, elders who teach, skills, personality as numbers, inheritance.
4. **Community.** Shared decisions, taxes in goods that pay for shared buildings and researchers, festivals.
5. **Events and seasons.** Drought, bad harvest and fire. Winter makes clothing and stores matter.
6. **50 to 100 people on one consumer GPU,** then several villages.

## Risks to watch

| Sign | What to do |
|---|---|
| A step in M2 to M4 changes an old hash with `shifts` 0 | Stop and fix it; the old path must not change |
| Deaths rise between M3 and M4 | Compare time use first, not food numbers |
| Good on seeds 1–20, poor on 101–140 | Undo the last tuning step; do not tune on 101–140 |
| The model does worse than the built-in brain | Look at choices per job; improve the prompt, not the economy |
| Population stops at the limit | Slow births through `birth_reserve`; do not raise the limit |
