# Goal
OpenEmergence goal 8, "living nature": a forest that has to be looked after, a second crop that grows in winter, and chickens. What a village takes from nature it has to give back, and a person watching can see it doing so.

## How a person uses it
- Same commands, flags and admin panel as before. Everything happens by itself in `openemergence serve`.
- **Forest**: a felled tree leaves a stump. It grows back slowly, and only near other trees. When the forest gets thin, woodcutters plant a sapling where they felled a tree. Stump, sapling and tree look different on the map.
- **Winter roots**: late in autumn and in winter farmers plant roots instead of grain. They look different from grain on the field.
- **Henhouse**: a stone village builds henhouses. Tapping one says how many hens live there, how many eggs lie ready, and that hens eat from the store. Foragers fetch the eggs.
- The feed tells the first sapling, the first winter roots, the first henhouse, and when hens are slaughtered in a hungry time.
- `run` prints one line a day with the stage and the number of quarry pits, workshops, henhouses, hens, standing trees and tools. `--metrics` writes the same numbers.

## Success looks like
All runs use the stub on the default map. A game day is 144 ticks.
1. **The forest lasts**: on seeds 1-5, 512 and 650 at least 40% of the trees the map began with stand on day 200, and saplings were planted on every one of them.
2. **Winter gives food**: on seeds 1-5 roots are harvested in the winter of every year after the first.
3. **Chickens belong to the village**: at least 4 of the seeds 1-5 have a henhouse with living hens and gathered eggs on day 200.
4. **Hens cost before they give**: a hen eats from the store, also in winter. With less than a day of food in store hens are not fed: they lay nothing and are slaughtered one by one for food. Once there is plenty again, new hens come.
5. **Nobody starves for it**: on seeds 1-5, 512 and 650 no more people starve by day 200 with `nature` 1 than with `nature` 0.
6. **No dead end**: a village on a map where every tree is a stump gets wood again, and one whose hens are all gone gets hens again.
7. **The numbers can be changed**: every important number is a rule in the admin panel.
8. **Old villages stay as they are**: a world saved before this goal loads with `nature` 0 and goes on with the same state hash, also with `--rules rules/thriving.json`. Switched on in such a world it works from the next day; switched off again, nothing breaks and the save still loads.
9. **It reads well** at 1280x800 and 390x844: stump, sapling and tree, grain and roots, and a henhouse can be told apart, and no names run over each other.
10. The outcomes of goals 4 to 7 still hold, with exact replay and at most 10 questions per villager per day.

## Facts about the target
OpenEmergence is an original game, so this section is the game's own rules (version 0.9.0).
- **Trees**: felling a tree gives 2 wood and leaves a stump that is a tree again after `stump_regrow_days` (2) days, wherever it stands. The square stays a tree square all the time, so nobody walks over a stump.
- **Fields**: one crop. It ripens in 288 ticks, twice as fast in the rain, gives 3 food, and does not grow in winter.
- **The year** (rule `years`): spring, summer and autumn of 10 days each, then a winter of `winter_days` (10).
- **Food**: berries and crops are `food` in the store, fish is counted apart. Eggs are `food`.
- **Stages**: wooden camp, stone village, town. A stage allows buildings (`stages` in `internal/sim/village.go`).

**Known from measurements** (0.9.0, seeds 1, 2, 512, 650):
- A map of 64 begins with 119 to 245 trees. With trees that take 10 days to grow back, 66 to 109 of them are stumps on day 200.
- On seed 512, a poor map, 10 days instead of 2 left 27 people instead of 52 on day 100: too slow a forest holds a poor village back.
- A village of 50 people eats about 140 food a day and has close to 2000 in store in good times.

**What may change.** All numbers below are first guesses and free to choose, by trying them on these seeds.

**The rule `nature`** (0 or 1) switches all of this. It is 1 in a new world, does nothing while `evolve` is 0, and is not in `rules/thriving.json`.

## Conventions
- Everything new is part of the save, the metrics and the state hash; replay stays exact. With `nature` 0 the state hash is the one from before this goal.
- Everything that depends on chance comes from the world's seed. Nothing may depend on the order in which Go walks through a map.
- New drawings follow the style of the pixel art in `web/art/`.

## Done means
- CI runs outcomes 4, 6, 7, 8 and 10, and outcomes 1 and 5 on seeds 1 and 512. The other outcomes run before the release.
- A release on tag `v0.10.0`, as in goal 7: the linux x86_64 binary with the CHANGELOG section as notes, and the image.
- The README has a chapter on the forest, the crops and the chickens, with the numbers that were chosen. README and CHANGELOG say only what the program really does.

## Non-goals
Exact balance (a later goal does all numbers together); lakes that run out of fish; sheep, cows, oxen, horses and carts; more than two crops; a new job or a new question for the villagers; sickness, fire, storms; stats and skills; a mayor; runs with a real model.

## Constraints
- Go 1.22 or newer, standard library only on the server.
- Frontend: plain JavaScript and the vendored PixiJS v8. No Node toolchain, no bundler, no CDN at runtime.
- New game code goes in a file of its own, because other work changes the same files at the same time.
- Tests never call a real model.
- Never commit build output, binaries, saves, metrics or sweep tables other than the ones in the README.
