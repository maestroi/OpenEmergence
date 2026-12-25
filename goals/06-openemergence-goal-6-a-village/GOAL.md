# Goal
OpenEmergence goal 6, "a village that grows": villagers look after their own needs in a sensible order, so the village feeds itself, builds homes and grows, on most maps and not only one. One command tries many settings side by side to show which work.

## How a person uses it
- Same commands, flags and admin panel as goal 5. `openemergence serve` shows a village that is larger after 30 game days than on day 1.
- Tapping a villager shows **what comes first for it now and why**: `hungry (82): walking to the storehouse, 23 food there`, `building the house: fed, food for 3 days in store`. The villager list shows the same in short.
- `run`, `serve`, `sweep` and the admin panel share goal 5's rules file, with every number this goal adds.
- `openemergence sweep --rules rules.json --vary FILE --seeds 1-20 --ticks 4320` runs every combination at the same time on half of the computer's cores (`--jobs N` changes that), with the stub and no model. It prints one row per setting, best first: how many seeds met the target, starved, starved while food was in store, houses, births and final population, and the seeds that failed.
- The day-by-day report says for each death what the villager was doing, how far it was from food, and how much food was in store.

## Success looks like
Each step is worth having without the next one. "Seeds 1-10" is `openemergence sweep --seeds 1-10 --ticks 4320` with the default rules.
1. **Many runs at once**: 200 runs of 30 game days finish in one `sweep` command, every row is the same as a single `run` with that seed and those rules, and running them side by side is at least 3 times as fast as `--jobs 1` on 8 cores.
2. **Needs come first**: on seeds 1-10, no villager starves while the village has food it could have walked to in time.
3. **The village lasts**: on at least 8 of seeds 1-10, nobody starves in 30 game days.
4. **The village grows**: on at least 8 of seeds 1-10 it has at least 3 houses, at least one birth, and at least 25 villagers alive on day 30 (from 20).
5. **It is not tuned to those maps**: with the same default rules, at least 7 of seeds 11-20 meet outcomes 3 and 4 too.
6. **The village keeps going**, in three steps, each on at least 8 of seeds 1-10 with the same default rules and `--ticks` raised to match:
   - **a season**: on day 90 (`--ticks 12960`) at least 20 villagers are alive, and at least one was born after day 30;
   - **half a year**: on day 180 (`--ticks 25920`) at least 20 are alive, and at least one was born after day 90;
   - **a year**: on day 365 (`--ticks 52560`) at least 20 are alive, and at least one was born after day 180.
7. **It can still go wrong**: with `--resource-scale 0.5` the village shrinks, and the report says why.
8. Goal 5's outcomes still hold, and so do goal 4's: refused proposals, visible choices, at most 10 questions per villager per day, autosave and exact replay.

## Facts about the target
OpenEmergence is an original game, so this section is the game's own rules.

**What comes first for the stub.** Every villager without a model follows this order. The first line that applies wins, and a lower one never holds up a higher one:
1. **Stay alive**: when hungry, get food from whichever source it can reach soonest: what it carries, the storehouse, a bush, a ripe field, fish. It puts work down for this and leaves early enough to arrive. Very tired villagers sleep, but a starving one wakes up, also at night, and goes to eat.
2. **Keep the village fed**: when the store holds less than 2 days of food, more villagers gather, farm and fish.
3. **Homes**: when the village is fed, gather materials and finish the site that is already open before opening another.
4. **Family and friends**: fed villagers with a home spend time with the people they live with.
5. **More**: extra storage, fishing huts and fields.

**What comes first for an AI.** A model decides for itself, survival included: this order is not forced on it. It is told what goal 5 lists, and the village's needs in the same words the panel uses. Only goal 5's safety net, when switched on, steps in for a starving villager. The outcomes above are measured with the stub; `compare` shows how a model does on the same worlds.

**What may change.** Unlike in goals 4 and 5, every default number of the game may get a new default in this goal: hunger per tick, what a meal gives, regrowth, crop yield, work times, carrying, building costs and distances, starting stock, how friendships grow, and what a birth needs. A default stays believable: a villager eats at least 2 meals a day, food must be gathered and carried, houses cost wood and stone, and nothing appears from nowhere.

**Known from goal 4** (seed 1, 30 game days, its default rules): 17 of 20 villagers alive, 3 starved, 1 house, no births. The other seeds from 2 to 6 end with 12 to 18 alive, and three of them build no house. An older build left running on seed 1 had 7 of 20 alive after 18,340 days: five farmers and two fishers, no food in store, no births. The food rules, by their own numbers: 20 bushes give at most 80 berries a day, 16 field tiles give 16 food a day, a villager needs about 4.8 meals a day, so 20 villagers need 96; fish comes on top.

## Conventions
- Settings used in a run are part of the save, the metrics and the state hash; replay stays exact. A goal-5 save still loads.
- `sweep` writes its full table as CSV with `--out FILE`.
- The new panel text works in both the desktop and the phone layout.

## Done means
- CI runs outcomes 1, 2 and 8 and a short form of 3 and 4; outcome 6 is too long for CI and runs before the release.
- A release on tag `v0.6.0`: the linux x86_64 binary on GitHub Releases with the CHANGELOG section as notes, and the image, as in goal 5.
- The README explains the order of needs and `sweep`, and shows the sweep table behind the chosen defaults.

## Non-goals
Trade, prices and money; roads; seasons; old age; fighting; new sprite art; sweeps with a real model.

## Constraints
- Go 1.22 or newer, standard library only on the server.
- Frontend: plain JavaScript and the vendored PixiJS v8 with the pixel art in `web/art/`. No Node toolchain, no bundler, no CDN at runtime.
- Tests never call a real model.
- Never commit build output, binaries, saves, metrics or sweep tables other than the one in the README.
