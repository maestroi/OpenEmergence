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
- **note**: the stub does not plant/harvest yet — wiring that is M5's
  (GOAL outcome 3's rain-vs-dry harvest comparison needs it); the engine
  actions and the field it needs are ready.

Related: [[Map render]], [[Headless run]], [[Living world serve]].
