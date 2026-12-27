# Goal
OpenEmergence gets a **Discoveries** page: whoever watches a village sees what it has found so far, on which day, and
that there is more to come.

## How a person uses it
- Open the village as always (`openemergence serve`). A button **Discoveries** opens the list, and a count beside or in
  it says how far the village is, for example `4 of 9`. Closing it brings back what was there before.
- **Found**: the name, the day and season it happened, and one line on what it gives the village.
- **Not found yet**: `???` with one small hint. The hint says what kind of trouble or growth leads there, and never
  names the thing itself.
- While the page is open and the village finds something, the entry changes by itself. Something found since your last
  look is marked as new, until you have seen it. That is remembered in this browser; there are no accounts.
- Everybody who watches can open it, also on a server that is watch-only or asks for an admin password.

## The nine discoveries
| Discovery | What brings it |
|---|---|
| House | people need a bed |
| Farm plot | food from the wild isn't enough |
| Fishing hut | somebody proposes one; villages without a model never build it |
| Quarry pit | the loose rocks run out |
| Well | people fought a fire and one of them had an idea |
| Stone village | 50 people, a home for everybody, and enough food, wood and stone in store |
| Henhouse | the village is a stone village |
| Town | a stone village that keeps growing its stores |
| Workshop | the village is a town |

The storehouse is there from the first day, so it isn't a discovery.

## Success looks like
1. **It is true**: with `--seed 1 --llm stub` and default rules the page shows on day 100 these eight as found: house
   day 3, farm plot 8, stone village 38, town, henhouse and quarry pit 39, workshop 40, well 75. The fishing hut is `???`.
2. **It gives nothing away**: the names of things not found yet are not in what the page shows or in what the server
   sends for this list.
3. **Found stays found**: with its day, after save and load, after a restart from the autosave, when the building has
   burnt down or was taken away, and in a village of many hundreds of days.
4. **Only what can happen**: with the rule `town` 0 there is no quarry pit, workshop or town in the list, with `nature` 0
   no henhouse, and with `evolve` 0 also no stages and no well. The count follows. What was found before a rule was
   switched off stays in the list.
5. **Old villages work**: a save from before life stories existed opens without an error. What already stood there counts
   as found, and says `before day N` where the day isn't known.
6. **Another village starts empty**: after "New world" or loading another save the list, the count and the "new" marks
   belong to that village.
7. **It reads well** at 1280x800 and 390x844: nothing is cut off, runs over something else or scrolls sideways, buttons
   are at least 44 pixels high on the phone, and the page can be opened and closed with the keyboard.
8. **It only looks**: a village plays exactly the same with this page open, closed or never opened; the state hash and
   replay are the ones from before.

## Facts about the target
The game's own code, measured on 0.11.0 (400 days, stub, default rules).
- The book of life stories (`internal/sim/lives.go`) already writes down the first building of a kind (`VillageHas`)
  and every new stage (`VillageStage`), each with its tick. It is in the save and not in the state hash.
- That list keeps only its latest 500 entries, and other news is in it too.
- An entry can appear a second time for the same kind; the earliest one is the discovery.
- The name in an entry is the one on the page: an upgraded house is written as `stone house`.
- A game day is 144 ticks, and the page counts from day 1.
- Days differ much per village. The well came on day 75, 115, 113, 90, 53 and 31 for the seeds 1, 2, 3, 5, 512 and 650;
  the stone village on day 38, 44, 52, 42, 130 and 44.
- None of these six villages built a fishing hut.

## Conventions
- The page looks and speaks like the rest of the game: the same colours, pixel art and plain words.
- `My person` (`web/person.js`, `cmd/openemergence/lives.go`) is a feature of the same kind, with its own files on both
  sides and a browser check, `checks/person-page.sh`.

## Done means
- Tests for outcomes 1 to 6 and 8, and `checks/discoveries-page.sh` for outcomes 1, 2, 6 and 7 in a real browser.
- A short chapter in the README and a line under "Unreleased" in the CHANGELOG.
- `./verify.sh` passes. One branch, ready for a pull request to `main`. No release.

## Non-goals
Writing, books and schools; new inventions; a tree of technologies; who made the discovery; changes to how a village
plays; new questions for the model; accounts.

## Constraints
- Go 1.22 or newer with the standard library only; plain JavaScript and the PixiJS that is already there. No new
  dependencies and nothing loaded from another site.
- Tests never call a real model.
- Never commit binaries, saves or pictures from a check.
