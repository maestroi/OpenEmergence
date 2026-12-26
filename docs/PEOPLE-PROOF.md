# Proof for the rule `people`

Written and committed before any village was played with the rule on. The points
don't change afterwards; what is missed is reported as missed.

How: `openemergence balance --targets targets/good-game.json`, 400 days, maps 64
and 128, the built-in brain, the game's own rules with `people` 1 against
`people` 0. Seeds 1-16 are for choosing the numbers of the rule. **Seeds
3001-3024 are the proof**: they are played with the final numbers, once.

| | Point | Needs, on each map |
|---|---|---|
| 1 | Off is the old game | the state after 400 days on all 24 seeds is the one of `origin/main` |
| 2 | Villages differ | the target of good-game.json is met: 8 people or more apart |
| 3 | At least 4 kinds of work | the target of good-game.json is met: in 80% of villages |
| 4 | Survival is not worse | as many villages live on as with the rule off, or more |
| 5 | Thriving is not worse | as many villages thrive as with the rule off, or more |
| 6 | Hunger is not worse | not more people starve in all 24 villages together than with the rule off |
| 7 | The work differs too, not only the number of people | how far apart villages are in the people per job (`targets/people.json`), added up over the 8 jobs, is at least 1.5 times that with the rule off |

The targets "stone village in time" and "winter is felt" are reported as well.

## Result

Seeds 3001-3024, 400 days, played with the final numbers of the rule. The points
above are as they were committed.

| | Point | Map 64, on / off | Map 128, on / off | |
|---|---|---|---|---|
| 1 | Off is the old game | 24 of 24 the same | 24 of 24 the same | met |
| 2 | Villages differ, people apart | 14.5 / 1.6 | 14.0 / 1.0 | met |
| 3 | At least 4 kinds of work, villages of 24 | 22 / 0 | 22 / 0 | met |
| 4 | Live on, villages of 24 | 24 / 24 | 24 / 23 | met |
| 5 | Thrive, villages of 24 | 24 / 24 | 24 / 23 | met |
| 6 | People starved, all villages together | 32 / 36 | 17 / 27 | met |
| 7 | How far the work differs, over 8 jobs | 20.8 / 5.9 (3.5 times) | 19.6 / 26.2 (0.7 times) | **missed on map 128** |
| | Stone village in time, villages of 24 | 20 / 21 | **17 / 22, its target is missed** | |
| | Winter is felt, villages of 24 | 0 / 0 | 0 / 1 | missed, as before |
| | Score of good-game.json, both maps | 0.85 / 0.74 | | |

What went wrong or stays weak:

- **Point 7 on map 128.** With the rule off the villages there already differ a lot in
  two jobs: 11.4 apart in quarriers and 8.3 in fishers. Nine villages keep 7 to 13
  people after stone from day 100 to 400, fourteen keep 1 to 3 (one died out), nearly
  all with the same 50 to 52 people. That looks like the distance to the rock, not the
  people; the distance was not measured.
  With the rule on that gap is smaller (5.5 and 6.9). Woodcutters and foragers differ
  more than before, farmers less.
- **Stone village in time, map 128.** 17 of 24, and the target needs 80%. The three
  villages listed as furthest off were too early, on day 33 to 36, where the target
  begins at day 40.
- **Hunger.** Four villages of 48 have a famine at the end of a winter, as many as with
  the rule off; seed 3010 on map 64 is in both. All four villages live on. Four famines is too
  few to call one side better.
- **Work for nothing.** Part of the 4 kinds of work is wood and stone cut when the
  store has no room, by people who like that work. It is lost. How much was not measured.
- Builders, haulers and toolmakers hardly differ: a grown village has little of that work.

## Again with nature (0.10.0), 26 December 2026

Main came in with the rule `nature`, and one thing changed: a woodcutter whose store
takes no more wood fells nothing, but plants until no stump is left and then takes other
work. Before that change people felled for a full store, and 2 of 20 villages (seeds
1-20, map 64, 200 days) kept less than 30% of their trees. The same seeds 3001-3024, so this is
a second look and no fresh proof. Off is the same rules with `people` 0.

| | Point | Map 64, on / off | Map 128, on / off | |
|---|---|---|---|---|
| 2 | Villages differ, people apart | 14.7 / 1.1 | 15.5 / 1.4 | met |
| 3 | At least 4 kinds of work, villages of 24 | 21 / 0 | **1 / 0** | **missed on map 128**, 3.5 in the middle village against 3.0 |
| 4 | Live on, villages of 24 | 24 / 24 | 24 / 23 | met |
| 5 | Thrive, villages of 24 | 24 / 24 | 23 / 23 | met |
| | Stone village in time, villages of 24 | **17 / 23** | 20 / 22 | missed on map 64 |
| | Winter is felt, villages of 24 | 1 / 0 | 1 / 0 | missed, as before |
| | Score of good-game.json, both maps | 0.82 / 0.74 | | |

- **The forest**: seeds 1-20 end with 72% of their trees or more, and nobody starves.
- **Kinds of work on map 128**: it was 22 of 24 with the felling for nothing. A grown
  village there needs few woodcutters. Real demand has to come from the balance round.
- Points 6 and 7 were not measured again on these seeds.
