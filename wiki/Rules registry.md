# Rules registry

The game-number registry behind the admin panel and the `rules` command
(internal/sim/rules.go, goal-5 M2a/M3a).

- 13 rules ship, every game number the engine reads via `World.Rule`
  (carry_cap, storehouse_cap, chop_work, chop_wood, stump_regrow_days,
  quarry_work, fish_work, fish_work_hut, eat_relief, energy_routine_at,
  bed_energy_per_tick, outside_energy_per_tick, house_beds). **verified**
  (source: rules.go `defaultRuleTable`; the QA probe counted 13 at
  `/api/admin/rules`).
- Defaults mirror the engine constants (sim.go CarryCap=10, EatRelief=30,
  StorehouseCap=100, …). **verified** (source).
- `Set` refuses unknown names and out-of-range values with
  `rule <name>: value <v> outside <min>..<max>`. **verified** (source +
  live 400 probe, NOTES 2026-12-23 QA entry).
- `openemergence rules` prints `{"rules":[{name,unit,default,min,max}]}`
  (cmd/openemergence/rules_cmd.go) — the M3a increment, the same document
  shape `--rules FILE` (M3b) takes. **verified** (our build: item check
  rc 0, 13 entries, jq shape assertion green; unit gate
  TestG5M3aRulesCommand pins carry_cap 10/1..50, storehouse_cap 100/10..1000,
  eat_relief 30/5..100).
- `--rules FILE` on run and serve (cmd/openemergence/rules_file.go,
  `applyRulesFile`) applies the document before the first tick; an entry
  without a `value` keeps its default, so the printed document is itself a
  valid file (M3 replay-identical leg). Unknown name / out-of-range value
  exit 2 with the registry's message. **verified** (our build: item check
  rc 0 — `unknown rule __nope__`, `rule carry_cap: value 51 outside 1..50`,
  good file prints `survivors:`; serve with a bad file rc 2 before
  listening, serve with the good file serves carry_cap value 10; unit gate
  TestG5M3bRulesFileRefusals/TestG5M3bRunTakesRulesFile).
- Related: [[Walking skeleton]], [[Save and load]] (admin changes ride the
  save, M2c), [[Checks yardstick]].