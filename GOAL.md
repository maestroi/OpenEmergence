# Goal
OpenEmergence goal 7, "a village becomes a town": a village never runs out of stone for good, it can become a town, and in a town people make tools that make their work faster. A person watching can always see what the village still needs for its next stage.

## How a person uses it
- Same commands, flags and admin panel as before. `openemergence serve` shows the stage in the top bar. A stone village now shows what is missing for the next stage, just as a wooden camp does.
- On the map there are two new buildings: a **quarry pit**, where quarriers dig stone, and a **workshop**, where somebody makes tools. Tapping one says what it is, what it gives and why it stands there.
- The top bar shows the tools in store beside food, wood and stone. Tapping a villager shows whether they have a tool.
- The feed tells the big moments: the quarry pit is finished, the village is now a town, the first tool is made.
- `run` prints the stage, the quarry pits, the workshops and the tools in its day-by-day report, and `--metrics` writes them to the file.
- The admin panel has the new rules with the other ones.

## Success looks like
All runs use the stub. A game day is 144 ticks.
1. **Stone lasts**: `openemergence run --seed N --ticks 17280` ends as a stone village or a town for the seeds 512, 612, 621 and 650, on the default map. On seeds 1-3 stone still comes into the store between day 100 and day 150, after the loose rocks are gone. A day without new stone is fine.
2. **A town can be reached**: at least 3 of the seeds 1-5 are a town within 200 days, on the default map. No village is a town before it was a stone village.
3. **Tools help**: a worker with a tool finishes the same work in fewer ticks than one without, for farming, chopping, quarrying and building. A tool wears out after a number of uses, and then the worker goes on without one until there is a new one.
4. **The numbers can be changed**: every important number of the quarry pit, the workshop and the tools is a rule, with the other ones in the admin panel.
5. **First things first**: making tools never takes wood or stone that an open building site or a missing house or storehouse is waiting for, and nobody makes tools while there is less than 2 days of food in store.
6. **Nobody starves for it**: on seeds 1-5 nobody dies of hunger by day 120 with `town` 1 in a village where nobody does with `town` 0.
7. **Old villages stay as they are**: a world saved before this goal loads with `town` 0 and goes on exactly as before, with the same state hash, also when it is loaded with `--rules rules/thriving.json`.
8. **It reads well**: a stone house and a big storehouse are called that in the text on the map, no longer "house" and "storehouse". The new buildings, the tools and the missing conditions are readable on the desktop (1280x800) and on the phone (390x844).
9. The outcomes of goals 4 to 6 still hold, with exact replay and at most 10 questions per villager per day.

## Facts about the target
OpenEmergence is an original game, so this section is the game's own rules.

**What is there already** (version 0.8.0). Seasons, old age and generations (the rule `years`), layout, map sizes and stages. A village has a stage: it starts as a wooden camp and becomes a stone village when it has 50 people, a home for everybody, food for 3 days, 60 wood and 40 stone. The stages, their conditions and what they allow are one table, `stages` in `internal/sim/village.go`; `internal/sim/evolve.go` does the rest. The rule `evolve` switches it.

**Quarry pit.** A building of 2x2 squares with a door, like a storehouse. It can be built from the wooden camp on and costs only wood, so a village without any stone can still build one. Quarriers work at it from its door. It never runs out, but gives stone more slowly than a loose rock. A village without a model builds one when the rocks it can reach are nearly used up, and uses loose rocks first.

**Town.** The third stage, after the stone village. Its conditions are of the same kind as those of the stone village, and a healthy stone village can meet them.

**Workshop.** A building of 2x2 squares with a door, allowed from the town stage on. A village wants one.

**Tools.** One kind of tool, good for farming, chopping, quarrying and building. A tool is made in the workshop from wood and stone, is kept in the store, is taken by a worker who has none, and wears out by use. Fishing and picking berries need no tool.

**The new job.** Somebody who works in the workshop is a `toolmaker`. It is one more job in the list a villager chooses from in the morning, with or without a model. A villager with a model gets one short fact extra, only when tools are short.

**The rule `town`** (0 or 1) switches all of this. It is 1 in a new world, does nothing while `evolve` is 0, and is not in `rules/thriving.json`.

**Known from measurements:**
- A rock holds 10 stone and is then gone. On a map of 64 most villages have used up every rock between day 60 and day 80.
- 4 of 72 villages on a map of 64 never had the 40 stone for a stone village and stayed a camp for good. Seeds 512, 612, 621 and 650 are four of them.
- A village reaches the limit of 60 people around day 60. More people is not what a town gives.

**What may change.** The numbers of the quarry pit, the workshop, the tools and the town conditions are free to choose, by trying them on seeds 1-5. The conditions of the stone village stay.

## Conventions
- Stage, buildings and tools are part of the save, the metrics and the state hash; replay stays exact. With `town` 0 the state hash is the one from before this goal.
- Everything that depends on chance comes from the world's seed.
- New drawings follow the style of the pixel art in `web/art/`.

## Done means
- CI runs outcomes 3, 4, 5, 7 and 9, and outcome 1 on seeds 512 and 650. The other outcomes run before the release.
- A release on tag `v0.9.0`: the linux x86_64 binary on GitHub Releases with the CHANGELOG section as notes, and the image, as in goal 6.
- The README's chapter on a village that evolves covers the quarry pit, the town, the workshop and tools, with the numbers that were chosen.

## Non-goals
Exact balance: all numbers of the game are balanced together in a later goal, so whether tools pay for themselves is not measured here. Changes to seasons and old age; metal, power, machines and mills; a school or a well; stats and skills; trade and money; a mayor; a higher limit than 60 people; a new web framework; runs with a real model.

## Constraints
- Go 1.22 or newer, standard library only on the server.
- Frontend: plain JavaScript and the vendored PixiJS v8. No Node toolchain, no bundler, no CDN at runtime.
- New game code goes in a file of its own where that is reasonable, because other work changes the same files at the same time.
- Tests never call a real model.
- Never commit build output, binaries, saves, metrics or sweep tables other than the ones in the README.
