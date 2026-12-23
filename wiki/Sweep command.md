# Sweep command

Goal-6 `sweep` — one command, many settings side by side (GOAL outcome 1).

## Shape (verified — our build, `cmd/openemergence/sweep.go`)
- `sweep --vary FILE [--rules FILE] [--seeds 1-20 --ticks T --llm stub --jobs N --out FILE --safety-net on|off]`; vary file = JSON array of `{"name", "rules": {overrides}, "target": {"alive","houses","births"}}`.
- Rule overrides go through the goal-5 registry (`Ruleset.Set`) before the first tick; unknown/out-of-range names refused rc 2 before any run.
- Each (setting, seed) steps a fresh `sim.NewWorld(seed)` + `llm.NewStub(seed)`; rows equal a single `run` with that seed and rules (our build: equivalence test `TestSweepRowMatchesASingleRunWithThatSeedAndRules`, gate bullet in CHECKS.md).
- Contract pinned by `checks/G6M1.sh` (still red until M1 closes): stderr startup line `sweep: settings=N seeds=M runs=R jobs=J` + per-seed lines ending `run=ok`; stdout table only; `--out` CSV header exactly `setting,met_target,starved,starved_food_in_store,houses,births,final_pop,failed_seeds`; aggregates summed over seeds; best first (met_target desc).
- M1a (skeleton) landed the job pool already (`--jobs` default = half the cores); M1 adds nothing structural, only the yardstick's full 200-run proof.

## Measurements (our build, 2026-12-23)
- Item check rc 0: `sweep --vary [a,b] --seeds 1-2 --ticks 144 --llm stub` → header + 2 rows, `a 0 0 0 0 0 40` (final_pop summed: 20+20).
- `eat_relief: 5` at 1440 ticks collapses seed 1 to 0 alive (default: 18) — the knob is column-visible at that length; at 144 ticks no knob's columns move (dead end for short equivalence tests).
- 4 runs × 144 ticks ≈ 1.8 s single-process; a 4320-tick stub run ≈ 11 s (State of M1 / LESSONS), so G6M1's 200-run leg needs `--jobs 8`.