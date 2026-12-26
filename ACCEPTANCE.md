# ACCEPTANCE — goal 9, "fire and the well"
All with the stub. The numbers M1-M19 are those of PLAN.md. A day is 144 ticks, a year 40 days.

M1: A house burns down — an admin starts a fire; the feed says where and why; unfought, the wooden house becomes a ruin; saved, loaded and replayed exactly. Check: `TestFireBurnsDown`.
M2: Fire on the map — smoke, flames and ruin are drawn, also at night, and the button beside the rain starts one. Check: `checks/G9page.sh fire`.
M3: Nobody enters flames — people leave a burning building and do not walk to it for work, food or bed. Check: `TestFireKeepsOut`.
M4: People carry water (MVP) — adults who are close and not starving stop or wake, draw at the shore and put the fire out. Check: `TestFireFought`.
M5: Fires come by themselves — by the level of `disasters`, by season and cause, never in the first 20 days. Check: `TestFireComes`.
M6: Fire spreads — to buildings with at most one free square between, at most 1, 2 or 5 lost; rain ends it; a store takes its share of the goods along. Check: `TestFireSpreads`.
M7: Ruins are cleared — the last store and half of the homes are spared, ruins go and the village builds again. Check: `TestFireNoDeadEnd`.
M8: Fire can kill — nobody at level 1, at most one per fire at 2, only who fights or sleeps inside, always with a line naming person and cause. Check: `TestFireDeaths`.
M9: Fires in the report — `run` prints a line for every fire and `--metrics` has the same numbers. Check: `TestFireReport`.
M10: Somebody thinks of it — carriers may think of a well, cleverer ones sooner, one for certain after the third fought fire; nobody before the first. Check: `TestWellIdea`.
M11: The village builds wells — far from the shore, fields beside grow faster, and a fire near one is out in at most two thirds of the time. Check: `TestWellBuilt`.
M12: Knowledge lives in people — learned by building together and from a parent, lost with the last who knows, found again after a later fire. Check: `TestWellKnowledge`.
M13: Wells on the page — a tap says what a well is for, a villager shows what it knows, all told apart at 1280x800 and 390x844, no names over each other. Check: `checks/G9page.sh well`.
M14: New worlds have disasters — `disasters` is 2 in new worlds, 0 in every older save, which goes on with the same hashes; switching on and off mid-fire is safe. Check: `TestFireOldVillages`.
M15: Often but fair — outcomes 1 and 2 of GOAL.md on seeds 1-20, with deaths and losses within the level. Check: `checks/G9fire.sh fair`.
M16: Wells out of trouble — outcome 4 on seeds 1-20, no well before the first fire. Check: `checks/G9fire.sh well`.
M17: CI guards it — outcomes 3, 5, 7, 8 and 10 and a short form of 1 and 2 run in CI. Check: `checks/G9ci.sh`.
M18: Version 0.11.0 — the build prints it, the pins, the CHANGELOG section and the release workflow agree. Check: `checks/G9release.sh`.
M19: Release play — a fresh tester installs and plays it as the README says. No check.
