# Goal
OpenEmergence goal 7, "from stone village to town": a village never runs out of stone for good, it can become a town, and in a town people make tools that make their work faster. A person watching can always see what the village still needs for its next stage.

## How a person uses it
- Same commands, flags and admin panel as before. `openemergence serve` shows the stage in the top bar. A stone village now shows what is missing for the next stage, just as a wooden camp does.
- On the map there are two new buildings: a **quarry pit**, where quarriers dig stone, and a **workshop**, where somebody makes tools. Tapping one says what it is, what it gives and why it stands there.
- The top bar shows the tools in store beside food, wood and stone. Tapping a villager shows whether they have a tool.
- The feed tells the big moments: the quarry pit is finished, the village is now a town, the first tool is made.
- `run` prints the stage, the quarry pits, the workshops and the tools in its day-by-day report, and `--metrics` writes them to the file.
- The admin panel has the new rules with the other ones.

## Success looks like
All runs use the stub. A game day is 144 ticks.
1. **Stone lasts**: `openemergence run --seed N --ticks 17280` ends as a stone village or a town for each of the seeds 1-10, 512, 612, 621 and 650, on the default map. Between day 150 and day 200 every one of seeds 1-10 still brings stone into the store.
2. **A town can be reached**: on at least 8 of seeds 1-10 the village is a town by day 150, on a map of 64 and on a map of 128. No village is a town before it was a stone village.
3. **Tools help**: a worker with a tool finishes the same work in fewer ticks than one without, for farming, chopping, quarrying and building. A tool wears out after a number of uses, and then the worker goes on without one until there is a new one.
4. **Tools are worth making**: on at least 8 of seeds 1-10, from day 150 to day 200, the village brings in more goods per working villager than the same village with tools that have no effect.
5. **First things first**: making tools never takes wood or stone that an open building site or a missing house or storehouse is waiting for, and nobody makes tools while there is less than 2 days of food in store.
6. **Nobody pays for it**: on seeds 1-10 there are no more deaths and on average no fewer people on day 30 and day 120 than with the rule `town` on 0.
7. **Old villages stay as they are**: a world saved before this goal loads with `town` 0 and goes on exactly as before, with the same state hash, also when it is loaded with `--rules rules/thriving.json`.
8. **It reads well**: a stone house and a big storehouse are called that in the text on the map, no longer "house" and "storehouse". The new buildings, the tools and the missing conditions are readable on the desktop (1280x800) and on the phone (390x844).
9. The outcomes of goals 4 to 6 still hold, with exact replay and at most 10 questions per villager per day.

## Facts about the target
OpenEmergence is an original game, so this section is the game's own rules.

**What is there already** (version 0.7.0). A village has a stage: it starts as a wooden camp and becomes a stone village when it has 50 people, a home for everybody, food for 3 days, 60 wood and 40 stone. The stages, their conditions and what they allow are one table, `stages` in `internal/sim/village.go`; `internal/sim/evolve.go` does the rest. The rule `evolve` switches it.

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

**What may change.** The numbers of the quarry pit, the workshop, the tools and the town conditions are free to choose, by measuring on seeds 1-10. The conditions of the stone village stay.

## Conventions
- Stage, buildings and tools are part of the save, the metrics and the state hash; replay stays exact. With `town` 0 the state hash is the one from before this goal.
- Everything that depends on chance comes from the world's seed.
- New drawings follow the style of the pixel art in `web/art/`.

## Done means
- CI runs outcomes 3, 5, 7 and 9, and outcome 1 on two of the seeds. The other outcomes run before the release.
- A release on tag `v0.8.0`: the linux x86_64 binary on GitHub Releases with the CHANGELOG section as notes, and the image, as in goal 6.
- The README's chapter on a village that evolves covers the quarry pit, the town, the workshop and tools, with the numbers that were chosen.

## Non-goals
Seasons, old age and inheritance (somebody else builds these at the same time); metal, power, machines and mills; a school or a well; stats and skills; trade and money; a mayor; a higher limit than 60 people; a new web framework; runs with a real model.

## Constraints
- Go 1.22 or newer, standard library only on the server.
- Frontend: plain JavaScript and the vendored PixiJS v8. No Node toolchain, no bundler, no CDN at runtime.
- New game code goes in a file of its own where that is reasonable, because other work changes the same files at the same time.
- Tests never call a real model.
- Never commit build output, binaries, saves, metrics or sweep tables other than the ones in the README.
