# M3 M4 M5 merged gate

The merged goal-6 economy item (T5 2026-12-24): outcomes 2/3/4 ride ONE
`checks/G6M5.sh` run — `sweep --seeds 1-10 --ticks 4320 --llm stub` with the
default rules, one table, three column sets asserted from it (M3
starved-with-food-in-store column 0 + every per-seed `starved_food=` count,
M4 >=8/10 seeds `starved=0` + seed-1 alive >=17 baseline, M5 >=8/10 seeds
houses>=3/births>=1/alive>=25 + row births = per-seed sum).
G6M3.sh/G6M4.sh stay as regression gates with the same assertions.

## Measured (2026-12-25, this tree, jobs engine)
- **verified (our build)**: `sh checks/G6M5.sh` → `PASS: … starved-with-food-in-store 0 (column and every seed)` / `PASS: … 10 of 10 end with nobody starved; seed 1 alive 47 >= 17` / `PASS: … 10 of 10 grow …; row births 247 = sum 247` / `G6M5.sh: PASS (all three column sets …)` rc 0. The [[State of M3]] margin-delivery cause and [[State of M5]] birth co-binder are gone on the jobs engine (review §1 table), so no economy work remains for the item — only the script's assertions.
- **verified (our build)**: negative control — a copy of the script with `hunger_per_tick: 4` fails the M3 leg: `FAIL: starved-with-food-in-store column is 8, want 0 (ACCEPTANCE M3)` rc 1. The assertions are falsifiable, not vacuous.
- **ruled out**: any remaining product change for this item — the one sweep table already shows all three columns met (lead review 2026-12-25: CSV `default,10,0,0,128,247,447`).

Related: [[State of M3]] (causes, loop-owned), [[State of M5]], [[Sweep command]].