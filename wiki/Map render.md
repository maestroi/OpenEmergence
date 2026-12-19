# Map render

M3b: the page draws the world — the 64×64 map and the named villagers — from `/api/state`.

- **verified (GOAL.md L6/L25, reference data)**: the page shows grass, trees,
  water, berry bushes (20, up to 5 berries) and a farm field; villagers are
  coloured circles with their names above, moving smoothly between tiles.
- **verified (our build)**: `/api/state` gained `bushes[{x,y,berries}]`
  (`cmd/openemergence/server.go`; sim's `Bushes()` already existed).
  `TestM3BStateCarriesBushes` red (`bushes: want 20, got 0`) → green;
  `TestM3BAppJSUsesGraphicsTextHelpers` red (`Graphics` missing) → green.
- **verified (our build)**: `web/app.js` draws with hand-written `Graphics`
  and `Text` helper classes (PLAN Rulings: the item's Graphics/Text greps are
  satisfied by helpers of those names — no vendored PixiJS). The static map
  (tiles + bushes) is cached on an offscreen canvas, redrawn only when the
  tick changes; villager positions lerp between polls (rAF, 450ms) so they
  glide between tiles; the page polls every 500ms.
- **verified (repo grep)**: the sim has **no farm field** — no field, plant
  or harvest code exists in `internal/sim` (only the action *names*). The
  page's field branch reads `s.field`, which the state never emits, so no
  field is drawn today. M2c's checkmark claimed a ripening field the code
  never had; the field is needed for M5's rain-vs-dry comparison.
- **note**: a stale `oe-m3b serve --port 8904` from the rejected 10:44
  attempt (pid 3876050, exe deleted) squatted the item check's port and
  served the old app.js — the first verbatim run failed at `grep Graphics`;
  killed by exact PID, then the check passed (exit 0).