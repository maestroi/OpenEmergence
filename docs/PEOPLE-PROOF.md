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
