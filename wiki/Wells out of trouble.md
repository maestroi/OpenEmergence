# Wells out of trouble

Goal-9 M16 (PLAN "Wells out of trouble"): `checks/G9fire.sh` mode `well` — the level 2 runs of the M15 cache must stand wells by day 400.

## What the check does (our build)
- Reads only `L2-S<seed>-D400.json` from the shared binary-sha-keyed cache (`/tmp/opencode/g9fire/<sha256>/`); replays what is missing (a changed binary — the M16 `ruins`/`oldest_ruin` day fields — forces a fresh 20-run level-2 set, ~50 s on 8 jobs).
- Requires with jq: last day row `wells` ≥ 1 in ≥15 of 20 villages; no day row before the village's first fire record with `wells` or `knowers` > 0; last row `oldest_ruin` ≤ 40 days (the new `DayStat.Ruins`/`OldestRuin`, dayJSON `ruins`/`oldest_ruin`, report-only, out of the hash — `DIRECTION`'s watch list). Prints per seed the day of the first fire, first who knew, first well.

## Measured on the defaults (our build, no tuning needed)
**verified** (our build): 20/20 villages stand 2-3 wells on day 400 at level 2 with the default rules; first fire days 22-158, first who knew 22-250, first well 24-251 (the well follows the knower by 0-5 days everywhere); no ruin standing at the end (oldest_ruin 0). The idea/well/build chain needs no tuning at the defaults — GOAL outcome 4's calibration holds on all 20 seeds. Evidence: `sh checks/G9fire.sh well` → rc 0; `sh checks/G9fire.sh fair` re-run after the binary change → rc 0 (73/200/566 fires, unchanged bands).

## Falsifiability
**verified** (our build): tampered cache — seven last-day `wells` zeroed → `FAIL: only 13 of 20 villages stand a well on the last day, want 15` rc 1; one last day `oldest_ruin` 50 → `FAIL: seed 1: a ruin stands 50 days old at the end, cap 40` rc 1; one pre-fire day-50 row `knowers` 1 → `FAIL: seed 1: 1 day rows before the first fire carry wells or knowers` rc 1. Restored → rc 0. `TestM16RuinMetrics` (internal/sim/m16_ruins_test.go) pins the two new DayStat fields on a prepared ruin pair (red before the change: `row.Ruins undefined`).

## Notes
- Related: [[The village builds wells]] (M11), [[Somebody thinks of it]] (M10), [[Knowledge lives in people]] (M12), [[Often but fair]] (M15, the cache this reuses), [[Fire in the report]] (the day rows).
- The ruin-age legs pass vacuously at the defaults (no ruin stands at day 400 — ruins are offered after `ruin_days` 3 and cleared); the tamper control proves the leg is read, not that a real over-40 ruin cannot occur.