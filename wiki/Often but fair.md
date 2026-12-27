# Often but fair

Goal-9 M15 (PLAN "Often but fair"): the fire rates and fairness caps of GOAL outcomes 1 and 2, measured on real play, in `checks/G9fire.sh` mode `fair`.

## What the check does (our build)
- Builds the binary; caches each metrics file at `/tmp/opencode/g9fire/<sha256 of the binary>/L<level>-S<seed>-D<days>.json` (temp name then `mv`), so modes share runs and a changed binary never reads old ones.
- Plays what is missing (seeds 1-20 x levels 0-3 x 400 days) with `xargs -P "$(nproc)"`, `--llm stub`, a rules file setting only `disasters`; a failed run fails the check. ~12.3 s per run, ~3 min cold on 8 cores, ~6 s warm.
- jq requires: fires/year (records / (20 seeds x 10 years)) 0.2-0.5 / 0.7-1.3 / 2-4 at levels 1/2/3, none at 0; no record before day 20; day-200 population 20+ in >=18 villages at L2 and 20+ in >=14 villages at L3 (GOAL outcome 2; a QA re-verify fixed the first version, which wrongly required only 14+ people at L3); no fire death at L1, <=1 per record and in <1/5 of records at L2; <=1/2/5 lost per record at L1/L2/L3. One line per village and per level. Wrong mode or no jq: exit 1.

## Measured on the defaults (our build, no tuning needed)
**verified** (our build): seeds 1-20, 400 days: 73/200/566 fires = 0.365/1.000/2.830 a year at levels 1/2/3 (bands 0.2-0.5, 0.7-1.3, 2-4), 0 at level 0, none before day 20; day-200 populations 40-58 in every village (20+ needed in 18/20 villages at L2 and 14/20 at L3, cleared with room); 0 fire deaths at levels 1-2 (3 at level 3, uncapped there); most lost per fire 1/2/5 at L1/L2/L3. So the M5 cleared-roll rates (wiki/Fire comes by themselves.md) carry into real play — a burning fire blocks the next day's roll, but the measured play rates still sit inside the bands. Evidence: `sh checks/G9fire.sh fair` -> rc 0 (full cold run 2m57s first ever, then `verify: OK`).

## Falsifiability
**verified** (our build): tampered cached metrics — L1 record with day 5 -> `FAIL: level 1: 1 fire records began before day 20`; L3 fire with `lost` 7 -> `FAIL: level 3: a fire lost 7 buildings, cap 5`; all L2 day-200 populations 0 -> `FAIL: level 2: 0 villages reach 20 people on day 200, want 18`; seven L3 day-200 populations set to 15 -> `FAIL: level 3: 13 villages reach 20 people on day 200, want 14 (GOAL outcome 2)`; PATH without jq -> `FAIL: jq missing`; `sh checks/G9fire.sh bogus` -> rc 1. Each rc 1.

## Notes
- Related: [[Fire comes by themselves]] (the roll math this measures), [[New worlds have disasters]] (the `disasters` default 2), [[Fire in the report]] (the metrics `fires` records this reads).
- The cache key is the binary sha256: any product change re-plays all 80 villages; that is the intended guard, and M16 (`well` mode) reuses the same runs.
- Trap found: a shell function called after `set -- $(files L)` clobbers the positional-parameter file list — pass the list through a global (`FL`) instead.