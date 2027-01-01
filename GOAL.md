# Goal
In an OpenEmergence village a house belongs to a family, and the village grows as far as its homes, its food and its land allow, for whoever
watches it in the browser.

## How a person uses it
They run `openemergence serve`, open the page and let the village live. Every family has a house of its own: the couple, their children, a
grown child who has no partner yet, an old parent who is left alone. A big family fills its house. Whoever has no family shares with others
like that, never squeezed in with a family while there is another place. When two people become a couple they get a house, and if there is
none the village builds one.

A click on a house shows whose it is and how full: "Home of Ana and Ben's family: 7 of 10." The village's line says what growth waits for,
in plain words: "Growing", "Waiting for homes", "Waiting for food" or "No land left to build on". After some years the village stops
growing by itself, and people are still born when others die.

In the admin panel they set how many people a stone house holds for one family and for people who are not one family, and `people_max`,
which is now only a safety limit.

## Success looks like
1. **A family lives together.** Over 12 villages (seeds 1 to 12, `--llm stub`) on day 200: no couple lives apart, no small child
   lives away from a living parent, and at least two in three grown children without a partner who have a living parent live with one,
   counted over all villages together.
2. **A house belongs to one family.** On the same day at most one house in ten holds two families (a family here is a couple or a parent
   with a child). People without family may share a house together.
3. **Nobody is packed in.** A stone house holds at most 6 people who are not one family and at most 10 of one family. A wooden house holds
   5, as it does today. Nobody lives outside for more than 10 days while the village has the wood to build.
4. **Demand builds houses.** A couple without a house of its own makes the village want one. There is no fixed number of houses. A house is
   never ordered while a fitting one stands empty.
5. **Growth follows space, food and homes.** Couples have children when there is a home for them, enough food and land to build and farm on.
   When one of them runs short births slow down before anybody goes hungry, and pick up when it is there again. The village's line names
   the one that is short, and a test proves that it is the true one.
6. **Villages level off by themselves.** The admin panel lets `people_max` go up to 1000. Set to that, 6 villages (seeds 1 to 6)
   of 700 days stop growing: over the last 100 days the
   number of people stays within 15 percent of its average. No village dies out. Deaths by hunger are no more, per person and day, than
   in version 0.17.0 on the same seeds.
7. **`people_max` is a safety limit.** It is 150 in a new village. When it is what stops growth, the village's line says so.
8. **The page shows it** at 1280x800 and at 390x844: the family and how full the house is, and the village's line. With 150 people the page
   has no errors, and drawing the badges takes no more than twice the time it takes with 60.
9. **Save, load and replay are exact**, also when saved on the day a family moves.
10. **It stays fast.** A day of a village of 60 people takes at most a tenth longer to work out than before this goal.

## Facts about the target
Measured with the built-in brain on the version this goal starts from:
- A house gets built when fewer than two places are free or a couple has no house of its own (`homesShort` in
  `internal/sim/household.go`). There is no limit on the number of houses.
- `room` in the same file says how many people a house holds: 5 in a wooden house, 10 in a stone house, whoever they are. A stone house is
  made for two couples (`couples: 2` in `internal/sim/village.go`), so two families often share one.
- With `people_max` 60, four villages on day 300 had 15 to 18 houses, and 3 to 9 of them held people who are not one family. Couples were
  never apart. Of 115 grown children with a living parent (with and without a partner) 15 lived with one.
- With 6 places in every stone house and no limit on people, four villages had 111 to 157 people in 24 to 33 houses on day 300, food for 6
  to 10 days, nobody without a home, and 21 to 24 deaths in all. With 10 places it was 86 to 195 people in 18 to 24 houses.
- **Nothing but `people_max` stops growth today.** With 6 places in every stone house, played for 700 days (100800 ticks):

  | `people_max` | villages | people in the last 300 days | starved, in all | least food in the last 300 days |
  | --- | --- | --- | --- | --- |
  | 60 | 6 (seeds 1-6) | 45-60 | 2 | 9 days |
  | 150 | 6 (seeds 1-6) | 126-150 | 2 | 5.6 days |
  | none | 4 (seeds 1, 3, 4, 6) | 49-374 | 1215 | 0 days |

  Without a limit each village grew to between 316 and 374 people, ran out of food and lost most of them.
- `crowd_places` makes couples wait longer as the village gets close to `people_max` (`birthGap` in `internal/sim/years.go`). It knows
  nothing of land, homes or food.
- Homes are given out in `assignHomes`; whoever chose the plan to live near somebody moves house too (`internal/sim/ownplans.go`).
- Every person means more questions for the AI. The limit on questions stays as it is.

## Conventions
- The page looks and speaks like the rest of the game: the same colours, pixel art and plain words. Panels are built as `web/PANELS.md` says.
- Rules stay in `internal/sim`. Numbers a person may want to change are rules in the admin panel like the others.
- A new version means a new village. So write nothing for older saves, and add no switch that brings the old behaviour back.

## Done means
- Tests for outcomes 1 to 7, 9 and 10, and a script under `checks/` for outcome 8 in a real browser. Villages are played side by side, each
  once for all the outcomes it can answer. The 12 villages stop at day 200 and take at most two minutes on 4 cores.
  Tests that are not about growth play with `people_max` 60, so all the tests together take no longer than before this goal. The 700 days
  of outcome 6 are a proof that is started by hand, with its table in the README; a shorter test that fails when growth never slows runs always.
- Tests that hold the exact state of a village get the new state, because every village plays differently now. Tests that ask how a village
  does keep asking that.
- The README's chapter about families and growth, a line in ARCHITECTURE.md and one under "Unreleased" in the CHANGELOG. "More people by
  default" leaves IDEAS.md.
- `./verify.sh` passes. One branch, ready for a pull request to `main`. No release.

## Non-goals
A mayor who plans for the village, and letting the AI decide whether a couple has a child: those are the next steps. So what the land can
still feed and house is worked out in one place, in words and numbers that can later be put in a question. Also not: houses with more floors or other new buildings; a larger map; families that quarrel or part; choosing who lives where by hand; more
questions for the AI; saves from versions before this goal.

## Constraints
- Go 1.22 or newer with the standard library only; plain JavaScript with what is already in `web/vendor`. No new dependencies and nothing
  loaded from another site.
- Tests never call a real model.
- Never commit binaries, saves or pictures from a check.
