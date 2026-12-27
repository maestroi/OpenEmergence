# Goal
OpenEmergence goal 9, "fire and the well": a village can be struck by fire, people put it out with water they carry, and out of that trouble somebody gets the idea for the first invention, the well. Whoever watches can always see why something was lost.

## How a person uses it
- Same commands, flags and admin panel as before. Everything happens by itself in `openemergence serve`.
- **How rough life is**: the admin panel has the rule `disasters`: 0 off, 1 calm, 2 normal, 3 harsh. It can be changed at any moment in a running village.
- **A fire**: first there is smoke over a building and a line in the feed that says where and why. Then flames. People nearby stop their work, or wake up, and carry water from the nearest shore. If they are too late the building is a ruin, and the fire may reach the next one.
- **Start a fire**: the admin panel has a button beside the one for rain, also when `disasters` is 0.
- **The idea**: after a fire the feed may say "Mira fought the fire and thought of a well". From then on the village can build wells. Tapping a well says what it is for.
- **Knowledge**: selecting a villager shows what it knows. The feed says when the last one who knew how to build a well has died.
- `run` prints a line for every fire: the day, the building, the cause, how long it burned, what was lost and who died. `--metrics` writes the same numbers.

## Success looks like
All runs use the stub on the default map unless it says otherwise. A game day is 144 ticks, a year 40 days.
1. **As often as the level says**: over seeds 1-20 and 400 days there are on average 0.2 to 0.5 fires a year with `disasters` 1, 0.7 to 1.3 with 2 and 2 to 4 with 3. With 0 there is none, and never one in the first 20 days.
2. **Hard but fair**: on seeds 1-20, 20 people or more are alive on day 200 in at least 18 villages with `disasters` 2, and in at least 14 with 3.
3. **Water decides**: of two equal fires, the one with a well within 5 steps is out in at most two thirds of the time of the one with 20 steps to the shore. Without anybody to fight it a wooden house always burns down.
4. **The well comes from trouble**: no village has a well, or somebody who knows about wells, before its first fire. With `disasters` 2 at least 15 of the seeds 1-20 have a finished well on day 400.
5. **Knowledge can be lost and found again**: when the last one who knows dies, no new well is begun, wells that stand keep working, and a later fire can bring the idea back.
6. **Every loss has its reason**: each ruin and each death by fire has a line in the feed that names the building or the person and the cause.
7. **No dead end**: a fire never takes the last storehouse and never leaves fewer than half of the homes. Ruins are cleared or built up again, and nobody walks into flames to reach work, food or bed.
8. **Old villages stay as they are**: a world saved before this goal loads with `disasters` 0 and goes on with the same state hash, also with `--rules rules/thriving.json`. Switched on there it works from the next day; switched off in the middle of a fire, the fire goes out and nothing breaks.
9. **It reads well** at 1280x800 and 390x844: smoke, flames, a ruin and a well can be told apart from each other and from a building site, also at night, and no names run over each other.
10. The outcomes of goals 4 to 8 still hold, with exact replay and at most 10 questions per villager per day.

## What a fire is
- **Cause**: in summer the heat, in the other seasons a hearth in a building where people live. Summer and winter are the likely seasons.
- **What burns**: every finished building except the quarry pit, the farm plot and the well. A stone house and a big storehouse burn half as fast.
- **Spreading**: only to buildings with at most one free square between. At most 1 building is lost in one fire with `disasters` 1, 2 with 2, and 5 with 3.
- **Rain** puts a fire out.
- **A storehouse** that burns takes its share of the goods with it.
- **A burnt home**: its people sleep outside until they have another one.
- **People**: a fire can kill, but rarely, and only somebody who fights it or sleeps inside. With 1 nobody dies; with 2 at most one person in one fire, and in fewer than one of five fires.
- **Who helps**: adults who are close and not starving. It needs no question to the model.

## What an idea is
- After a fire each adult who carried water has a chance to think of the well, higher with more intelligence. With the rule `people` on 0 everybody has the same chance. After the third fire that people fought, one of them does for certain.
- Knowledge belongs to people. Whoever builds a well together with somebody who knows learns it, and so does a child from a parent.
- Keep "who knows what" as one short list for each person, with "well" as its only entry for now. The next goal adds writing, which keeps that list from getting lost. No tree of technologies and no general system.
- **The well**: costs 4 wood, 10 stone and 24 work, and takes 2x2 squares. A village that knows how wants one for every 20 people, close to buildings that are far from the shore. Field squares within 5 steps grow a quarter faster outside winter.

## Facts about the target
OpenEmergence is an original game, so this section is the game's own rules (main, after 0.10.0).
- **Water**: river and lake squares never change. Rain never comes by itself: only the button in the admin panel makes it rain, for one day.
- **The year** (rule `years`): spring, summer and autumn of 10 days each, then a winter of `winter_days` (10).
- **Buildings** are 2x2, a farm plot is 4x2. A house costs 10 wood, 4 stone and 12 work, a storehouse 15, 6 and 20.
- **People** have strength, dexterity, intelligence and charisma from 1 to 10 (rule `people`) and live about 120 days (`life_days`).
- **Stages**: wooden camp, stone village, town. A well needs no stage, only somebody who knows.

**Known from measurements** (seeds 1, 2, 3, 512, 650, day 200):
- A village has 43 to 56 people, 16 to 20 houses and 7 to 10 storehouses.
- The building in the middle is 7 to 13 steps from water, the furthest 19 to 46.
- Most buildings have one free square between them and the next.

**What may change.** The numbers in "What a fire is" and "What an idea is" are first guesses and free to choose, by trying them on these seeds. The outcomes, the four levels and who can die at which level are fixed.

**The rules.** `disasters` is 2 in a new world, does nothing while `evolve` is 0, and is not in `rules/thriving.json`. It counts all disasters together, because later goals add other kinds. The rule `fire` (0 or 1) switches this one kind. Every important number is a rule in the admin panel.

## Conventions
- Everything new is part of the save, the metrics and the state hash; replay stays exact. With `disasters` 0 in a world where nobody ever started a fire, the state hash is the one from before this goal.
- Everything that depends on chance comes from the world's seed. Nothing may depend on the order in which Go walks through a map.
- New drawings follow the style of the pixel art in `web/art/`.
- A feed line that says "first" is told once in the life of a village.

## Done means
- CI runs outcomes 3, 5, 7, 8 and 10, and outcomes 1 and 2 on a few seeds. The other outcomes run before the release.
- A release on a version tag, as in goal 8: the next minor version after the one in `VERSION`, the linux x86_64 binary with the CHANGELOG section as notes, and the image.
- The README has a chapter on disasters, fire and the well, with the numbers that were chosen. README and CHANGELOG say only what the program really does.

## Non-goals
Writing, books and schools (the next goal); other disasters such as sickness, storms and floods; forest fires; weather that changes by itself; a fire brigade as a job; new questions for the villagers; a mayor; exact balance (a later goal does all numbers together); runs with a real model.

## Constraints
- Go 1.22 or newer, standard library only on the server.
- Frontend: plain JavaScript and the vendored PixiJS v8. No Node toolchain, no bundler, no CDN at runtime.
- New game code goes in files of its own, because other work changes the same files at the same time.
- Tests never call a real model.
- Never commit build output, binaries, saves, metrics or sweep tables other than the ones in the README.
