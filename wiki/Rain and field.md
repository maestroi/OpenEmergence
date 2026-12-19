# Rain and field

M5a: the farm field exists in the sim, rain is a god action, and the page
draws both. GOAL.md L9/L25 are the reference data (no external spec).

- **verified (GOAL.md L9/L25, reference data)**: rain lasts one game day
  (144 ticks); crops grow twice as fast while it rains; the field has 16
  tiles; a planted tile ripens in 288 ticks dry / 144 raining and gives 2
  food on harvest.
- **verified (our build)**: `internal/sim` gained `FieldTile` (16 tiles at a
  fixed 4×4 block at (30,30), carved to grass, excluded from bush placement),
  `World.Rain()` (`rainUntil = tick + DayTicks`), `IsRaining()`, plant/harvest
  in `execute` (refusals: off-field, already planted, unripe, hands full), and
  the field joined `StateHash` (GOAL L32). `Rain*` tests pin 144-vs-288
  ripening and the one-day rain (`go test ./internal/sim -run Rain` → ok).
- **verified (our build)**: `run --rain-at TICK` fires `Rain()` at that loop
  index (`stepRun` in cmd); `/api/rain` (POST, under the world mutex) sets it;
  `/api/state` now carries `rain` (was a dead field, always false) and
  `field[{x,y,ripe}]`; the page has a Rain button (POSTs `/api/rain`) and
  draws 96 `#85c1e9` droplet rects per frame while `state.rain`, plus the 16
  field tiles — proven headlessly via oe-mapshot (`TestM5aPageRainHeadless`:
  droplets only when raining, button POST recorded, dry world draws none).
- **verified (our build)**: item check (PLAN L99) exit 0; pre-M5a build's
  `/api/rain` → 404 (curl exit 22) as the negative control; M2/M3/M4 yardsticks
  still PASS (the carved field shifts bush/villager placement slightly; seed-1
  10000-tick survival holds). Evidence: `.git/openloop-evidence/M5a.txt`.
- **verified (our build, M5)**: the stub now works the field — `VillagerView`
  carries OnField/FieldPlanted/FieldRipe/NearestFieldX/Y (sim-computed), the
  stub harvests ripe / plants bare / walks to the nearest actionable tile
  (night sleep and eat outrank field work), applied plant/harvest chain like
  eat/gather, and walkers patrol the field rows when nothing is actionable
  (GOAL L27: arriving ends a move → ask). `go test ./internal/llm -run TestM5`
  → ok: rain harvest 121 > dry 107 (seed 1, 2000 ticks); `sh checks/M5.sh` →
  PASS; M2 survival (10/10 at 10000 ticks) holds. Patrol is load-bearing:
  on-ask harvesting alone ties 116/116 (ripe queue waits ~27 ticks, cycle
  ≈315, so rain's ~100-tick first-cycle head start never completes an extra
  cycle). Evidence: `.git/openloop-evidence/M5.txt`.
- **ruled out**: counting harvests by per-tile field-state transitions —
  chained harvest+replant happen in one tick (planted→planted) and are
  invisible to snapshots; count decisions (DayStats) instead.

Related: [[Map render]], [[Headless run]], [[Living world serve]].
