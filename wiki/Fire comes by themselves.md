# Fire comes by themselves

Goal-9 M5 (PLAN "Fires come by themselves"): fires start without the admin button.

## How it works (our build)
- `fireDay()` (internal/sim/fire.go) is called every tick of `Tick` (right after `callHelpers`) and acts only at the tick `dice(144, "hour", day)` picks for that day — once a day, at most one fire.
- Gates: not `disastersOn()`, day < `fire_safe_days` (default 20), raining, or a fire already burning — no roll at all.
- Chance: `dice(100000, "fire", day) < fire_chance * levelPct`, `levelPct` = `{0,35,100,300}` by level, `fire_chance` default 40 (0-1000). A quarter of it in spring and autumn; with `years` 0 (season name "") always five eighths — which equals the with-seasons year average (25c/40 per day), so both shapes give the same fires-per-year.
- Cause and targets: summer → `the summer heat`, every building with `fireReason` ""; every other season and years 0 → `a hearth`, only houses in which somebody lives (`someoneLives`: a living villager with `Home == i`). Picked by `dice(len(ok), "fire", tick)` from the list in list order; empty list → no fire.
- Rules read at the roll, so changing `disasters` counts from the next roll. **verified** (our build): `TestFireComes` strikes a day above level-1 chance at `disasters` 2 and nothing at 1.

## Measured (our build)
**verified** (our build): over 40000 rolled days on a `hamlet(20, 0)` with the fire cleared after each hit: 0.35-ish/1.0/3.0 fires per 40-day year at levels 1/2/3 (bands 0.2-0.5, 0.7-1.3, 2-4 pass), none at 0; level-2 seasons spring 100-ish, summer 400-ish, autumn 100-ish, winter 400-ish (summer and winter above the other two); no cause/season mismatch; nothing before day 20. Evidence: `go test ./internal/sim -run '^TestFireComes$' -count=1 -v | grep -q '^--- PASS: TestFireComes'; echo rc=$?` → `rc=0`. Negative controls (/tmp copies): safe-days gate removed → `level 3: 1 fires in the first 20 days` FAIL; spring/autumn quarter removed → `level 1: 0.599 fires a year, want 0.2-0.5` FAIL.

## Test traps found
- A prepared world never runs `yearsTick`, so `calendar.Start` stays 0 and `Season()` computes `day/10` from the absolute day — without wrapping `calendar.Start = day/40*40` in the test every day reads as winter (first run: 1622 fires, all winter).
- `Season()` returns `Name` "" when `yearsOn()` is false (years 0 or shifts off) — the same shape as years 0, which is what the five-eighths and hearth rules hang on.
- The GOAL outcome-1 bands are met by the defaults (fire_chance 40) with the formula above; M15 still re-measures on seeds 1-20 with real play (a burning fire blocks the next day's roll, so play rates sit a little below the cleared-roll rates).