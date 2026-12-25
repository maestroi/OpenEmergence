# Death report

GOAL L9 ("How a person uses it"): the day-by-day report says for each death
what the villager was doing, how far it was from food and how much food was
in store. T5 (2026-12-24) dropped outcome 7's scarce milestone and its play
but retained this leg as "an ordinary test is enough".

- **The form** (verified — the retired `checks/G6M8.sh` pinned it, the item
  text of PLAN M9 names it): `Name: died (starved: was <action> <N> tiles
  from food, <M> food in store)` in the `run` feed (`Name: action (reason)`,
  main.go); the serve feed keeps `Name died: cause` (server.go) and
  `deaths[]` keeps the bare cause for the panel list.
- **Our build: the engine carries the fields since M9 (2026-12-25, d7192e4)**
  — engine.go captures the doing before `Action="grave"` and the store before
  the dead villager's carry goes back; `nearestFoodTiles` (survival.go) is
  the Manhattan distance to the nearest berry bush, ripe field tile or
  storehouse-with-food, nearest-bush fallback. Pinned by
  `TestG6M9DeathReportNamesDoingDistanceAndStore` (prepared starving +
  exhausted deaths — re-pinned needs, ~0.07 s; red on the pre-M9 code with
  `Mira: died (starved)`). The test rides `./verify.sh` inside G6M9.sh.
- **Our build: the scarce world no longer dies** — seed 1 @4320
  `--resource-scale 0.5` ends 51 survivors / 0 deaths (measured on the M9
  tree); the retired G6M8's 19-death record predates the jobs engine. The
  ordinary test must therefore never depend on a scarce run.
- **Ruled out: restoring seed-1 starvation deaths** — the thriving default
  world is death-free (47/0, identical at the T4 fix's base and HEAD; NOTES
  2026-12-24 T4-guard), so G4M5's old starvation-death leg could never go
  green on a correct product; re-recorded death-free with M9 per T3 item 5.
- **Ruled out: `--resource-scale 0.5` as the death source for the test** —
  T5 bars the scarce milestone; prepared deaths are the ordinary form.

Related: [[Stub survival order]], [[State of M5]], [[Checks yardstick]].