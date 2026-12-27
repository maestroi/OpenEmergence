# ACCEPTANCE — goal 8, "living nature"
All with the stub. The numbers M1-M8 are those of PLAN.md. A day is 144 ticks.

- M1: with `nature` 1 a stump grows back after `tree_days`, only near a standing tree, and never depending on map order; with 0 as before. Check: Go test `TestNatureForest`.
- M2: below `plant_below` woodcutters plant saplings; a map with only stumps gets trees and wood again. Check: `TestNaturePlanting`.
- M3: roots are planted late in autumn and in winter, grow in winter and give `root_food`. Check: `TestNatureRoots`.
- M4: a stone village builds two henhouses; hens eat, lay, multiply, are slaughtered when food is short and come back; foragers bring the eggs in. Check: `TestNatureHens`.
- M5: `nature` is 1 in new worlds and 0 in every older save; saving, loading, replay and switching are exact. Check: `TestNatureSaves`.
- M6: outcomes 1, 2, 3 and 5 of GOAL.md on real runs. Check: `checks/G8nature.sh`.
- M7: the page shows saplings, roots, henhouses, hens and eggs, on desktop and phone, without names that overlap. Check: `checks/G8page.sh`, then a play test.
- M8: version 0.10.0 with its pins, CHANGELOG, README and CI. Check: `checks/G8release.sh`.
