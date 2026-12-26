# Nature metrics

Goal-8 M6: the metrics and `run` carry the nature counts, and
[[Checks yardstick]] `checks/G8nature.sh` reads the GOAL outcomes from them.

- The metrics day rows carry `trees` (tile Tree, not a stump), `saplings`
  planted, `roots` harvested, `henhouses`, `hens` and `eggs` gathered that
  day; the counters reset at the day's turn with the other day counters
  (engine.go `endTick`). **verified** (our build: cmd
  `TestG8NatureMetricsCarryNatureCounts`/`TestG8NatureMetricsNatureOff`).
- `run` prints one extra line a day, riding the calendar like the season
  line (with `years` 0 the report tells of no days at all,
  TestYearsOffReport): `day N: stage <stage>, pits <n>, workshops <n>,
  henhouses <n>, hens <n>, trees <n>, tools <n>`; the season line and the
  `tools: N` line stay as they were. **verified** (our build: the tests pin
  both lines).
- Measured, nature 1, 28800 ticks, stub (our build): trees standing 63-100%
  of the map's (seed 2 the thinnest at 63%, seed 1 94%); saplings planted
  227-411; roots harvested in every winter of years 2-5 on seeds 1-5; 5 of
  seeds 1-5 end 2 henhouses with 16 hens and 1992-2376 eggs gathered; 0
  starved deaths with nature 1 and with nature 0 on all 7 seeds. No rule
  value needed changing (the M5 T1 fix's `tree_days` 4 stands; the plan's
  tuning order tree_days/plant_below/hen_feed/hen_eggs never came into
  play). **verified** (our build: `sh checks/G8nature.sh` rc 0, report
  `.git/openloop-evidence/G8nature.txt`).
- GOAL "Done means" asks CI for outcomes 1 and 5 on seeds 1 and 512: ci.yml
  now runs `sh checks/G8nature.sh 1 512` after the goal-7 town step (~5s).
  **verified** (the YAML parses; the CI-shape command run locally rc 0).
- Negative controls (our build): a copy with `w.daySaplings++` removed fails
  outcome 1 (`planted no sapling`), one with `w.dayEggs++` removed fails
  outcome 3 (`only 0 of seeds 1-5 ...`), both rc 1 — the check can fail.
  **verified**.