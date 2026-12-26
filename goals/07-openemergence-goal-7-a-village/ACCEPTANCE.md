# ACCEPTANCE — goal 7, "a village becomes a town"
All with the stub. The numbers M1-M8 are those of PLAN.md. A day is 144 ticks.

- M1: with the rule `town` 1 a village whose loose rocks are nearly gone builds one quarry pit from wood alone and brings in stone from it; with `town` 0 nothing changes. Check: Go tests `TestTownPit`.
- M2: `town` is a third stage after the stone village; a prepared stone village that meets its conditions becomes a town and builds one workshop. Check: `TestTownStage`.
- M3: a toolmaker makes tools at the workshop from wood and stone out of the store, never from what a site, a missing house or a missing store waits for, and not with less than 2 days of food. Check: `TestTownToolmaker`.
- M4: a worker with a tool needs fewer ticks for farming, chopping, quarrying and building; a tool wears out. Check: `TestTownTools`.
- M5: `town` is 1 in new worlds and 0 in every older save; saving, loading and replay are exact with a pit, a workshop and tools in use. Check: `TestTownSaves`.
- M6: outcomes 1, 2 and 6 of GOAL.md on real runs. Check: `checks/G7town.sh`.
- M7: the page shows the pit, the workshop, the tools, the stage and what is missing, on desktop and phone; a stone house and a big storehouse have their names on the map. Check: `checks/G7page.sh`, then a play test.
- M8: version 0.9.0 with its pins, CHANGELOG, README and CI. Check: `checks/G7release.sh`.
