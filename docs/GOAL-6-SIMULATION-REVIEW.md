# Goal 6 simulation review: from surviving to thriving

Reviewed: v0.5.2 (commit 2509cd9), 24 December 2026. The roadmap that follows from this review is in [GOAL-6-PROPOSAL.md](GOAL-6-PROPOSAL.md).

The loop's own goal 6 (draft PR #10) was running at the same time and is not in v0.5.2. Section 4.5 compares it with this work.

This review was written before any code changed. Its experiments ran in a scratch copy that is not part of this repository, and every table says whether it comes from the released game or from that prototype. **The core has since been built;** the results of the real game are in the [proposal](GOAL-6-PROPOSAL.md#status-the-core-is-built-and-off-by-default).

## 1. Executive summary

**The village starves because its people stand still, not because the land is too poor.** In a 30-day run, an adult spends 47% of the day idle, 17% walking and 1.3% doing productive work. Villagers act only when something asks them a question, then wait for the next question.

**Changing who drives the work fixes survival without changing one food number.** In the prototype, a villager chooses a shift ("farmer today") about twice a day, and the engine carries it out until the work is done, the body needs something or the day ends.

| 30 days, 20 seeds, stock food values | v0.5.2 | Prototype shifts |
|---|---|---|
| Alive at the end, mean (worst seed) | 15.8 (11) | 21.6 (19) |
| Deaths in all 20 villages | 84 | 1 |
| Births | 0 | 32 |
| Houses built | 9 | 130 |

**It combines well with PR #10.** The loop's goal 6 found better food values. With those values, shifts, a larger store and the new family rules, all 40 validation villages kept at least 19 of their 20 people for 30 days, for 100 days, and through the loss of the whole store and every crop.

**What I recommend:**

1. Add shifts and engine-run body care behind a rule that is off by default. Switch it on only when it passes on unseen seeds.
2. Keep PR #10's food values and make the store larger (300). Start the evening at 17:00 and tie births to food reserves.
3. Replace "birth per house" with couples and households. Today's bed rules block families.
4. Tell a small model which work is useful now. With the same shifts, that cut Qwen's losses from 25 to 1 of 80 people (section 4.4).
5. Ship ageing last. It emptied villages in most settings I tried, even with full stores.
6. Let technology lower the cost of food later: better food per item, better tools and shorter walks (sections 5.6 and 10).

**What is not solved.** Food still takes most of the working time. Without technology, about 12 of 20 adults must produce it, so 40% are free for other work. Ageing has no safe setting yet. A small model now survives and starts families, but its villages grow to only 68% of the size the built-in brain reaches.

## 2. Current implementation assessment

### Worth keeping

- **Deterministic engine with state hashes, saves and replay.** Every experiment here depended on it.
- **Rules registry** (`internal/sim/rules.go`): 13 game numbers with limits, `--rules FILE` and an admin panel. New numbers belong here.
- **Economy knobs, `--metrics`, `compare` and the supply ledger.** They need more columns, not a replacement.
- **Brain interfaces, the asynchronous model path, automatic clock speed and the safety net.** All can carry shifts.
- **Construction, storehouse, relations, memories and children.** The concepts are right. Some rules around them are not.

### Where the design works against the goal

| Part | What it does now | Effect |
|---|---|---|
| Asking for decisions (`engine.go`, `Tick`) | A villager acts on an ask: 06:00 plan, meeting, hunger, nap wake | Idle between asks |
| Plans | 3 to 6 single steps | A farmer plants one tile, then the plan runs out |
| Sustained work (`economy.go:83`, `SustainAllows`) | Multi-tick work continues only when the village is already well fed | A poor village is the one that cannot work: a poverty trap |
| Eating (`engine.go:414`) | One unit per meal, and only with empty hands at the store | About five visits a day are needed |
| Beds (`village.go:440`, `assignBeds`) | Handed out once, when a house is finished, in spawn order | Friends do not live together and beds of the dead are never reused |
| Births (`village.go:504`, `dayTurnVillage`) | One per house, needs two residents who like each other and a free bed | Depends on which strangers were housed together |
| Personality | One of ten phrases, used only as a line in the prompt | No effect on the built-in brain |
| Headless `run` with a model | One request at a time | A three-day test takes many minutes |

### Lessons already recorded, and what they mean now

Earlier goals tried pantry walks, freer sustained work, hut chains, more plots and parameter sweeps, and recorded them as dead ends. My tests agree: on the current engine none of them works. The conclusion "plots cannot pay off, because hungry farmers forage" was true for that engine. It is not a property of the economy: in the prototype, farm plots are built in the first days.

## 3. Root-cause analysis

### 3.1 Where the day goes

Average adult day (144 ticks of 10 minutes), 20 seeds, 30 days:

| Ticks per adult per day | v0.5.2 | Prototype, stock numbers |
|---|---|---|
| Idle | 68.0 | 6.5 |
| Walking | 24.7 | 76.3 |
| Productive work | 1.9 | 14.9 |
| Asleep at night | 40.1 | about 42 |
| Daytime naps | 7.3 | about 5 |
| Time with hunger above 70 | 36.4% | 6.6% |

### 3.2 The arithmetic of food

Hunger rises by 1 per tick and one food removes 30, so a villager needs **4.8 food a day**.

- **Demand** for 20 people is 96 a day.
- **Supply** is 80 from 20 bushes and 16 from the starting field: also 96, and only if nothing is missed.
- **A farm plot** costs 4 wood and 6 work and adds 8 food a day for good. Four plots add a third to the supply.

So the economy starts at break-even, and the way out is investment. Idle villagers never invest.

### 3.3 Balance problems and actual bugs

I switched on one fix at a time in the current engine (20 seeds, 30 days). "Rich" means food value 60.

| Fix alone | Stock: alive / deaths | Rich: alive / deaths (children) | Verdict |
|---|---|---|---|
| None | 15.8 / 84 | 15.8 / 126 (31) | |
| Eat until full | 16.4 / 73 | 15.8 / 126 (31) | Real flaw, small alone |
| Eat with full hands | 15.8 / 83 | 18.3 / 86 (35) | **Bug**, matters once food exists |
| Wake when starving | 16.1 / 79 | 15.8 / 108 (16) | **Bug**: sleepers starve beside food |
| Children may fetch food | 15.8 / 84 | 17.4 / 94 (0) | **Bug**: ends every child death |
| Hungry people walk to the store | 11.2 / 175 | 13.3 / 179 (0) | Harmful alone: empties the store |
| Longer naps | 16.9 / 62 | 15.2 / 100 (2) | People do less |
| Work always continues | 13.8 / 123 | 13.2 / 176 (32) | Harmful alone |
| All together | 14.7 / 107 | 12.9 / 147 (0) | Not a solution |

No combination came near 95% survival. The bugs are real, but the engine's way of driving work is the cause.

### 3.4 Classification of the failures in the brief

| Problem | Class | Evidence or cause |
|---|---|---|
| Starving while food is in store | Execution, accessibility | 67 of 84 deaths, but only 12 of those were within 15 tiles of a store |
| Hunger during sleep | Bug | 23 of 84 died asleep; sleep ignores hunger |
| Exhaustion and naps | Scheduling | 1.17 naps a day; waking from a nap is also one of the few things that triggers action |
| Depleted or contested targets | Execution | Half of the harvest attempts and 19% of the gather attempts are refused; nobody reserves a target |
| Interrupted production | Architecture | Work is forgotten after an interruption |
| Inventory limits | Bug | No meal at the store with wood in hand |
| Fishers eating their catch | Balance, transport | The shore is 16 to 20 tiles from the store: about 5 fish a day |
| Store full of materials | Distribution | One shared limit for food and materials |
| Circular dependencies | Architecture | Sustained work needs wealth, wealth needs sustained work |
| Births out of reach | Rule design | See 3.5 |
| Too much rests on single decisions | Architecture | One bad answer costs hours, not minutes |
| Slow model | Inference limit | 20 simultaneous 06:00 plans; see 4.3 |

### 3.5 Why there are no families

Three rules combine:

1. Beds go to whoever is homeless when a house is finished, so a home is a group of strangers.
2. A birth needs two housemates with 50 points each. A talk gives 5, and v0.5.2 villagers spend 0.1 ticks a day talking.
3. Lodgers fill the remaining beds, so a couple that does form has no room for a child.

## 4. Reproducible baseline results

### 4.1 The released game with the built-in brain

```sh
go build -o oe ./cmd/openemergence
for s in 1 2 3 4 5; do ./oe run --seed $s --ticks 4320 --metrics m$s.json; done
```

My five runs match the figures in the brief exactly: 17, 14, 13, 18 and 12 survivors, no births, seed-1 state `a8029c0ea6b8ce20`.

| Setting | Seeds | Days | Alive, mean (worst) | Starved / exhausted | Births | Houses |
|---|---|---|---|---|---|---|
| Stock | 1–5 | 30 | 14.8 (12) | 23 / 3 | 0 | 3 |
| Food value 45 | 1–5 | 30 | 16.8 (12) | 12 / 4 | 0 | 5 |
| Stock | 1–20 | 30 | 15.8 (11) | 75 / 9 | 0 | 9 |
| Food value 45 | 1–20 | 30 | 15.3 (4) | 85 / 14 | 5 | 35 |
| Food value 60 | 1–20 | 30 | 15.8 (6) | 118 / 8 | 39 | 35 |
| Stock | 1–20 | 100 | 13.9 (10) | 111 / 11 | 0 | 14 |

**Five seeds are too few.** Food value 45 looked like a clear gain on seeds 1–5 and was slightly worse than stock on 20. Doubling the food value did not raise the number of survivors either.

### 4.2 Speed

57% of the run time went to one function that scans the map for a building site every time a villager is described (`firstBuildTile`, `village.go:349`). In the scratch copy, a faster version of this and of path finding cut a tick from 1.6 ms to 0.15 ms. State hashes were identical on 20 seeds for 10 days and on 5 seeds for 30 days. This makes sweeps with many seeds practical, so it comes first in the roadmap.

### 4.3 Qwen 3.5 9B on the reference machine

RTX 4090, llama.cpp, 48 slots of 8192 tokens, thinking off. Each level ran for about 10 seconds, so read these as indications.

| Request | At once | Requests/s | Median | 95th percentile | Output tokens/s | GPU |
|---|---|---|---|---|---|---|
| v0.5.2 decision (775 in, 42 out) | 8 | 4.75 | 1.6 s | 2.0 s | 201 | 74% |
| | 16 | 5.46 | 2.7 s | 4.0 s | 227 | 79% |
| | 24 | 5.22 | 4.0 s | 6.1 s | 222 | 79% |
| | 48 | 4.99 | 7.9 s | 11.3 s | 212 | 84% |
| v0.5.2 plan (about 800 in, 195 out) | 8 | 1.54 | 4.4 s | 6.2 s | 315 | 75% |
| | 16 | 2.04 | 6.3 s | 8.7 s | 392 | 74% |
| | 24 | 1.98 | 9.5 s | 12.4 s | 376 | 77% |
| | 48 | 1.80 | 18.8 s | 26.4 s | 353 | 83% |

- **More than 16 requests at once gives no extra throughput**, only longer waits. At 48, plans exceed the 10-second default timeout.
- **The server reused no prompt tokens.** Every request pays for its full prompt. The server runs with `--ctx-checkpoints 0`; that this is the reason is my assumption, not something I tested.
- Memory use was about 18.6 GB of 24 GB, including the desktop.

### 4.4 Qwen 3.5 9B in the prototype

The same shifts and the same four villages (seeds 1–4, 10 days, food value 40). Only the chooser differs.

| Chooser | Alive, mean (worst) | Deaths of 80 | Births | Time spent hungry |
|---|---|---|---|---|
| Built-in | 20.8 (20) | 0 | 3 | 7.1% |
| Qwen, first prompt | 15.0 (10) | 20 | 0 | 15.6% |
| Qwen, second prompt | 13.8 (10) | 25 | 0 | 17.9% |
| **Qwen, corrected prompt** | **19.8 (19)** | **1** | 0 | 12.4% |
| Qwen, corrected prompt, better food (last row of 5.6) | 20.0 (20) | 0 | 0 | 12.9% |
| Own favourite work only | 13.8 (5) | 25 | 0 | 16.4% |
| Random | 10.2 (4) | 39 | 0 | 18.0% |

On four unseen villages, the second prompt lost 11 of 80 people and the built-in chooser none.

**With the first two prompts, the answers were valid but the choices were poor.** Three of 5,141 answers were invalid. Qwen used about 2.3 requests per adult per day. It differed from the built-in chooser in three habits, so I gave the built-in chooser each habit in turn (20 villages, 10 days):

| Habit | Deaths of 400 |
|---|---|
| None | 1 |
| Works through half of the evenings | 2 |
| Never fishes | 66 |
| Seven people build, whatever the food reserve | 132 |
| All three | 173 |

**Building while hungry and ignoring the lake kill the village.** My second prompt made the first of these worse: it always reported missing builders, even with an empty store.

The corrected prompt changes two lines. While there is less than 0.8 days of food, building and materials read "can wait until there is food for a day", and fishing reads "hands missing". Deaths fell from 25 to 1. I tuned it on these four villages, so it still has to prove itself on others and for longer.

**What Qwen still does worse:** it had no births in 10 days, built 13 houses against 23, and people were hungry more often.

**Why Qwen had no families.** A couple needs 50 points of friendship, and only talking earns them. Villagers with the built-in brain talk about 1.2 times a day, those with Qwen 0.15 to 0.18 times. The evening prompt listed unfinished work and never said what company leads to. I put 101 recorded evenings to Qwen with two texts:

| Evening text | Company | Rest | Keep working |
|---|---|---|---|
| Lists the choices only | 21% | 37% | 43% |
| Says that talking leads to friends, a partner, a home and children, and whether work is needed tonight | 49% | 46% | 6% |

With the second text, all six who kept working had a nearly empty store. To see whether 49% is enough, I gave the built-in brain these evening habits (40 villages, 30 days):

| Evening habits | Villages with a birth | Births | People, mean |
|---|---|---|---|
| Built-in brain | 40 | 675 | 36.8 |
| Qwen, first text | 2 | 6 | 20.1 |
| Qwen, second text | 34 | 212 | 25.3 |
| Qwen, second text, and people who rest at home chat with housemates at half the pace | 40 | 427 | 30.7 |

So two things are needed: say what an evening can lead to, and let ordinary life at home build friendships too. Both are in the real game now. There, four Qwen villages (seeds 101–104, 30 days) grew from 20 to 29.5 people on average, with births in all four and 1 death.

**Consequence for the design:** tell a small model what the village can use now and what a choice leads to, not only what exists. A wrong hint is worse than none.

### 4.5 The running goal 6 (PR #10)

Measured from the branch on 24 December, with its own default food values: food value 50, 3 food per tile, berries regrow every 24 ticks instead of 36, and 30 food at the start.

| 30 days | Seeds | Alive, mean (worst) | Deaths | Villages with a birth |
|---|---|---|---|---|
| v0.5.2 | 1–20 | 15.8 (11) | 84 | 0 |
| PR #10 | 1–20 | 22.1 (13) | 14 | 14 of 20 |
| PR #10 | 101–125 | 21.1 (17) | 24 | 15 of 25 |
| Prototype, food value 50 and 3 per tile | 101–125 | 35.7 (27) | 2 | 25 of 25 |

PR #10 is a large step forward on the old engine. The prototype's row also includes its evening, birth and housing rules, so shifts alone do not explain the whole difference.

## 5. Experimental balancing results

All results in this section come from the prototype with its built-in (non-model) chooser, unless stated otherwise.

### 5.1 Which part of the prototype does the work

Seeds 1–20, 30 days, stock numbers:

| Variant | Alive, mean (worst) | Deaths | Births |
|---|---|---|---|
| Full prototype | 21.6 (19) | 1 | 32 |
| Without farm plots | 21.4 (18) | 5 | 32 |
| One bite per meal | 21.2 (12) | 20 | 45 |
| One finished step per choice, then idle | 0.0 (0) | 400 | 0 |
| Full prototype, unseen seeds 101–140 | 21.6 (16) | 10 in 40 villages | 76 |

Persistence is essential. The last variant is harsher than v0.5.2, which asks more often, but it shows what single-step decisions cost.

### 5.2 One change at a time

| Change | Effect |
|---|---|
| Evening starts at 17:00, not 19:00 | Talks rise from 0.26 to 0.92 per adult per day; births from 32 to 358 under the stock birth rules |
| Storehouse 300, not 100 | Reserve at food value 40 rises from 1.8 to 3.0 days; survival barely changes |
| Harvest 3 per tile, not 2 | Little effect alone; useful together with better food values |
| Carry 20, not 10 | No gain: people hold food longer before delivering |
| Walking twice as fast | Large gain; see 5.4 |

### 5.3 The candidate on unseen seeds

Candidate: shifts, evening from 17:00, storehouse 300, childhood 12 days, 10 days between births, births only above 2 days of reserves, and households (section 9). Seeds 401 and up played no part in building the candidate; I used them to choose between food values 30, 35 and 40. The final test on seeds 101–140 is in section 11.

| Food value | Seeds | Days | People, mean (worst) | Deaths | Births | Reserve |
|---|---|---|---|---|---|---|
| 30 | 40 | 30 | 29.0 (20) | 6 | 365 | 1.9 days |
| 40 | 40 | 30 | 37.7 (26) | 2 | 710 | 2.2 days |
| 30 | 16 | 100 | 48.6 (35) | 15 | 472 | 1.8 days |
| 40 | 16 | 100 | 58.4 (34) | 18 | 632 | 2.3 days |

The population limit is 60, and most villages with food value 40 reach it around day 60.

**Disasters.** On one morning the whole store is lost and every crop fails (seeds 501–520):

| Food value | Disaster day | Deaths in 20 villages | Mean people before, and at the end |
|---|---|---|---|
| 30 | 15 | 120 | 21 → 29 on day 45 |
| 35 | 15 | 57 | not recorded → 38 on day 45 |
| 40 | 15 | 13 | not recorded → 49 on day 45 |
| 30 | 50 | 213 | 37 → 41 on day 80 |
| 35 | 50 | 101 | 43 → 53 on day 80 |
| 40 | 50 | 83 | 55 → 58 on day 80 |

Villages recover at every value, and far fewer people die at 40. With PR #10's food values, 40 villages lost 8 people in total over 46 days with a day-15 disaster.

### 5.4 How many people must produce food

20 adults, no births, storehouse 300. A fixed number may produce food; the rest build, then do work that feeds nobody. Producers could not be swapped, so real villages should do a little better.

| Producers of 20 | Food value 30 | Food value 40 | Food value 50, 3 per tile | Food value 40, double walking speed |
|---|---|---|---|---|
| 8 | 8.8 alive | 8.3 | 8.8 | 15.7 |
| 10 | 11.9 | 11.9 | 16.2 | 19.9 |
| 12 | 16.4 | 17.9 | 19.5 | 20.0 |
| 13 | 18.9 | 19.8 | – | – |
| 14 | 19.4 | 19.2 | 19.9 | – |
| 16 | 19.8 | 20.0 | – | – |

With PR #10's food values, one producer feeds about 1.7 people. With double walking speed it is 2. **Walking is the main limit.** Larger harvests or larger loads alone changed little.

### 5.5 Does the player's choice of brain still matter?

Seeds 1–20, 30 days, food value 30:

| How villagers choose | Alive, mean (worst) | Deaths |
|---|---|---|
| By what the village lacks | 27.1 (23) | 1 |
| Always their own favourite work | 14.1 (4) | 142 |
| At random | 5.0 (0) | 305 |

Shifts do not play the game for the villagers. Good and bad choices still decide whether a village lives.

Richer food softens this. With PR #10's values, random choices end with 22.9 people instead of 36.8, but most of those villages survive. That helps a small model, and it is also the upper limit for how generous the food should be.

### 5.6 Better food instead of more food

In real life and in strategy games, people escape subsistence because farming and tools improve. I tested whether that works here: each food gets its own value, so one item can fill a person more. 20 adults, no births, 30 days:

| Berry / fish / crop value | Extra yield | 8 producers | 10 producers | 12 producers |
|---|---|---|---|---|
| 40 / 40 / 40 | none | 8.3 alive | 11.9 | 17.9 |
| 40 / 40 / 40 | 4 per tile, 2 fish per catch | 8.7 | 15.1 | 19.5 |
| 20 / 40 / 60 | none | 5.7 | 8.8 | 13.9 |
| 40 / 60 / 80 | none | 8.8 | 17.2 | 19.6 |
| **40 / 60 / 80** | **3 per tile, 2 fish per catch** | 14.6 | **19.1** | 19.7 |

- **Better farm food and fish together free about half of the adults.** Neither larger harvests nor better values do it alone.
- **Do not make berries worse.** They carry the first days, before the farms pay. With berries at 20, villages starve at the start.
- **Better food per item helps more than more items,** because a villager carries only 10 of anything.

This makes a good reward for technology: begin with the hard economy and let the village earn the easy one.

## 6. Proposed resource economy

### 6.1 Recommended starting values

| Value | Now | Recommended | Reason |
|---|---|---|---|
| Decisions | Single steps | Shifts | Section 5.1 |
| Meals | One unit above hunger 70 | Until full, from hunger 60; supper from 40 | Fewer trips; nobody goes to bed hungry |
| Night hunger | Ignored | Wakes at 90 if food can be reached | Bug, 3.3 |
| `eat_relief` | 30 | 50, as in PR #10 | Safest of all values tested; demand falls from 4.8 to 2.9 food a day. Without PR #10, use 40 |
| Harvest per tile | 2 | 3, as in PR #10 | Together with food value 50, 40% of adults are free |
| `storehouse_cap` | 100 | 300 | Room for 3 days of food |
| Materials in store | Unlimited share | At most 40% of the room | Food always fits |
| Evening | None | From 17:00 | Time for company |
| Childhood | 4 days | 12 days | A life stage instead of a delay |
| Time between births | 3 days per house | 10 days per couple | Calmer growth |
| Food needed for a birth | 2 per person | 2 days of reserves | Follows the food value |
| Bushes, carry limit | 20, 10 | Unchanged | A larger limit had no useful effect |

PR #10 also lets berries regrow faster and starts with more food. I did not test those two changes with shifts.

**If 50 feels too generous,** 40 and even 30 also work in normal years. The price at 30 is about 6 deaths per village in a day-15 disaster.

### 6.2 Reserves guide the village

Express food as **days of reserves**, everywhere: in the prompt, the panel, the metrics and the rules.

| Reserve | Meaning | Suggested behaviour |
|---|---|---|
| Below 0.5 days | Danger | Everyone hears it; births stop |
| 0.5 to 1.2 | Low | More food work |
| 1.2 to 2.5 | Enough | Building and trades |
| Above 2.5 | Plenty | Growth, crafts, feasts |

These are signals to the villagers, not orders. Scarcity stays: the village still needs most of its adults for food, and a disaster still hurts.

### 6.3 Transport is the next lever

Test these in order, each on its own. I measured only a global doubling of walking speed, not these features.

1. **Better work places:** choose the bush, tree or shore with the shortest trip including the way to the store.
2. **Storehouses near the work,** which villagers can already propose.
3. **Paths** that appear where people walk often and are faster to walk on. They are visible progress and a natural first step in the tech tree.
4. **Haulers** with a handcart, once there is a trade to build one.

## 7. Recommended architectural improvements

1. **Three layers.** The body (engine, every tick), the shift (engine, until done) and the choice (brain, a few times a day).
2. **A shift is stored state:** what, why, since when, the target, and what it was doing before an interruption. It belongs in the save and the state hash.
3. **Targets are reserved** while someone is on the way, so two people do not walk to the same bush.
4. **Asks come from events and are spread out:** morning choices over 80 minutes, the evening choice, and "my work ran out". That is about 2 to 2.5 a day.
5. **A rule switches it.** `shifts` is 0 by default until the results hold, so existing recordings stay valid during development.
6. **An engine revision in the save.** Saves have no version field today. Add `rev`; a missing value means 1. Old saves keep loading and continue under the new rules. Replaying an old recording must stop with a clear message, not report a false mismatch.
7. **Headless runs ask in parallel** within a tick and apply the answers in villager order, so results do not depend on the network.

## 8. LLM versus deterministic responsibility boundaries

| The engine decides | The model or built-in brain decides |
|---|---|
| Eating, sleeping, waking | Which work to do today |
| Walking, reserving, carrying, delivering | Whether to spend the evening with others, resting or working |
| Finishing a started task | What to do when the work runs out |
| Whether an action is allowed | What to build, and where |
| Relationship points and birth conditions | Whom to seek out, court or avoid; what to say |
| Deaths, ageing, inheritance | Life choices: a trade, moving out, teaching a child |

**The test for a new decision:** would a sensible person think about it? If not, the engine does it.

**Keeping autonomy.** The engine never assigns work. It tells each villager what the village has and what the others are doing, and a villager may choose badly. Section 5.5 shows that this has consequences.

**A compact prompt.** The prototype sends about 365 tokens and accepts `{"do": …, "why": …}` with one of the listed options. An invalid or late answer falls back to the built-in choice and is counted.

**Valid answers are not good answers.** Section 4.4 shows that a small model can follow the format almost perfectly and still starve the village. The prompt therefore has to say which work is useful now, and the results must be judged by survival, not by the share of valid answers.

## 9. Life-cycle and social simulation design

### 9.1 Households before births

Tested in the prototype, once a day:

1. Two unattached adults who are not close kin and like each other (50 points both ways) become a couple.
2. A couple moves into a house without another couple.
3. Lodgers use free beds elsewhere first. Children live with their parents.
4. The village lacks a house when a couple has none of its own or its house is full. Counting free beds hides this need.
5. A couple with room, enough reserves and the right age can have a child.

One seed, 90 days, no ageing: counting beds gave 30 people; counting households gave 60, the limit.

### 9.2 Ageing must come last

200 days, natural death, food value 40, 8 seeds, population limit 100. Founders are 12 to 41 days old at the start.

| Life | Birth interval | Singles seek partners | People on day 200, mean (worst) |
|---|---|---|---|
| 60 days | 10 days | yes | 0 (0) |
| 90 | 10 | no | 0 (0) |
| 90 | 10 | yes | 8.5 (1) |
| 90 | 6 | yes | 24.9 (6), falling |
| **120** | **10** | **yes** | **39.0 (24), falling from 59** |

On 12 unseen seeds with a 120-day life:

| Food value | People on day 200, mean (worst) | Trend |
|---|---|---|
| 30 | 42.3 (36) | Steady since day 120 |
| 35 | 51.5 (27) | Slowly falling since day 120 |
| 40, with a disaster on day 100 | 44.5 (32) | Falling from 62 |

With PR #10's food values, 12 villages of 200 days ended with 35.5 people on average, but the worst had 4.

Villages died with full stores, because too few second-generation adults found a partner. Talking first to unattached people who are not family made the difference.

**Rule for the roadmap:** measure children per couple and the share of adults who ever pair. Switch ageing on only when the next generation is as large as the last.

### 9.3 Life stages

| Stage | Days | What changes |
|---|---|---|
| Child | 0–11 | Eats and sleeps at home, fetches its own food, follows a parent, learns that parent's work |
| Adult | 12–79 | Works, courts, raises children |
| Elder | 80 to about 120 | Shorter shifts, teaches, no more children |
| Death | 100 to 140, spread by seed | Belongings go to the household; friends remember |

The elder stage is a proposal. The prototype tested only the end of fertility at two thirds of the lifespan and death within a sixth of the average.

### 9.4 Personality, skills and relationships

- **Personality as numbers:** four traits from the seed (diligent, sociable, bold, caring). They change the built-in brain's weights, shift length, evening choice and how quickly two people warm to each other. The prompt describes them in words.
- **Skill:** each finished unit of work adds experience, up to 50% faster work. Start small: work is only 10% of the day, so skills cannot replace better transport.
- **Relationships:** in the prototype each pair has a fixed warmth (−2, 2, 4 or 7 per talk). Most people become friends slowly and some never do.

## 10. Long-term civilization progression

Each stage starts when the previous one is measured to be stable, not on a date.

| Stage | Opens when | New |
|---|---|---|
| 1. Fed village | 2 days of reserves for 10 days | Shifts, meals, stores |
| 2. Settled village | Every couple has a home | Households, children, paths |
| 3. Village with trades | 30% of adults are not needed for food | Carpenter, potter, cook; tools that save labour |
| 4. Generations | The next generation replaces the last | Ageing, teaching, inheritance |
| 5. Community | 50 people | Festivals, a meeting house, shared decisions |
| 6. Technology | Trades run for 50 days | A small tree: tools → cart → mill → school |
| 7. More villages | Everything above is stable | Trade, migration |

### Technology gives time back

In the prototype, more than four of five working hours still go to food. Technology should lower that share step by step, and each step should change one number that already exists:

| Discovery | Changes | Limit it answers |
|---|---|---|
| Better seeds | Harvest per tile 2 → 3 → 4 | Trips per meal |
| Nets | Fish per catch 1 → 2 | Time at the shore |
| Bread | Crop value 40 → 80, needs an oven and a cook | Items carried |
| Paths, then carts | Walking speed, load | Walking, the largest cost |
| Clothing | Less energy lost outdoors, later protection in winter | Rest |
| Better houses | Faster rest | Sleep |

- **Researchers** are adults the village can feed without their help. They turn working days into discoveries, so a village must first have a surplus. This is the core loop: food → free time → knowledge → less work for food.
- **Taxes** come after trades. A share of what people make goes to the village store and pays for researchers, elders and shared buildings. Villagers can agree on the share, so it becomes a social decision and not only a number.
- **Survival still comes first.** The engine feeds the body before any work, so a villager can plan a career without forgetting to eat.
- **If the technology goal starts from PR #10's richer values,** the first two steps are partly used up. Then start the tree with bread, nets and paths.

Do not start this in the present goal. It needs shifts and a stable surplus first.

**World events.** One small format is enough: a trigger (day, season or chance from its own random stream), an effect on existing numbers, a duration and a feed line. Start with drought, a bad harvest and a store fire. Villagers adapt through the same reserve signal they already receive. No event needs its own reaction code.

## 11. Proposed acceptance criteria

Tune on seeds 1–20. Judge on seeds 101–140, which nobody uses for tuning. Judge survival on 200 seeds (1001–1200): about one village in a hundred has a bad spell, so the same settings gave 6 deaths or 19 deaths on 40 seeds after a change in the order of eating equal foods.

Both columns are the prototype with the built-in chooser and all proposed rules.

| Target in the brief | Proposed criterion | Food value 40 | PR #10's food values |
|---|---|---|---|
| ≥95% survival, 30 days | 200 seeds: deaths at most 2% of founders, 95% of villages never below 18 people | Met: 0.5%, 199 of 200 | Met: 0.1%, no village ever below 20 |
| Sustainable food | Mean reserve on days 15–30 at least 1.5 days | Met: 2.3 | Met: 3.1 |
| Non-food workforce | 20 adults with 12 food producers lose at most 5% in 30 days | Not met: 10% | Met: 2.5% |
| Social time | At least 0.8 talks per adult per day in the first 30 days | Met: 1.07 | Met: 0.86 |
| Organic housing | Mean of at least 4 houses on day 30, all proposed by villagers | Met: 10.8 | Met: 11.3 |
| Natural families | A birth in at least 90% of villages by day 30 | Met: 40 of 40 | Met: 40 of 40 |
| Growth | Mean of at least 25 people on day 30 | Met: 38.2 | Met: 36.8 |
| Stable for 100 days | 40 seeds: 90% never below 18 people, all end with at least 20 | Met: 38 of 40, and all | Met: 40 of 40, and all |
| Recovery | Store and crops lost on day 15: 80% of people still there on day 20, 90% of villages back at their old size by day 45 | Met: 95%, 39 of 40 | Met: no net loss, 40 of 40 |
| Generations | 200 days with ageing: every village ends with at least 20 people, and the mean falls at most 10% over the last 50 days | **Partly:** worst 24, but falling | **Not met:** worst 4 |
| Choices matter | Random choices end with at most 75% of the people | Met: 40% | Met: 62% |
| Small model | Qwen 3.5 9B keeps at least 90% of the built-in brain's population after 30 days | 95% after 10 days, on tuning seeds | **Not met** in the real game: 68% after 30 days |
| Cost | At most 3 model requests per adult per day | Met: 2.1 | Met: 2.3 |

**Changes to earlier criteria.** Goal 4's seed-1 recordings and its "at least 15 of 20 alive" belong to the old engine. They stay valid while `shifts` is 0. The milestone that changes the default must replace them openly, one by one.

## 12. Risks, trade-offs and rejected alternatives

### Risks

| Risk | Response |
|---|---|
| A new engine invalidates saves, replays and recordings | Rule off by default, engine revision in saves, one milestone for the switch |
| The built-in brain hides model problems | Report both, always |
| All model villagers choose alike | Name the missing work in the prompt, let personality weigh in, count work per job |
| Too fast growth hits the limit and later leaves a missing generation | Births follow reserves and housing; replace the fixed limit with these two |
| Ageing ends villages | Ship last, off by default |
| Tuning to the test seeds | Separate validation seeds; never fewer than 20 |

### Trade-offs

- The engine takes over how work is done. Players see fewer small mistakes and more meaningful ones.
- Generous food values make disasters mild. That buys free time for trades, but events and technology must be tuned with it in mind.
- Shifts lower the number of model calls, so each answer matters more.

### Rejected

| Alternative | Why |
|---|---|
| Only raise the food value | At 60, deaths rose from 84 to 126 on the current engine |
| Only fix the bugs | At best 17.1 of 20 alive at stock values, 18.3 at food value 60 |
| Ask the model more often | 20 villagers already overload the 06:00 moment, and single steps remain single steps |
| A central planner that assigns work | Stable but lifeless; against the project's purpose |
| Only larger loads or harvests | Little gain alone (sections 5.2 and 5.6) |
| Two engines side by side for good | Double upkeep; the old one goes after the switch |
| A technology tree now | Nobody has time to use it until a third of adults are free |

### Limits of this review

- The prototype is about 1,200 lines and was not hardened. It has no save support and no replay. Its numbers show what is reachable, not what the first implementation will reach.
- Most settings ran on 8 to 40 seeds. Small differences between rows are noise.
- Qwen played four villages per setting, for 10 days. Those results show large effects only.
- The repository's own checks were not run, because no repository code changed.
