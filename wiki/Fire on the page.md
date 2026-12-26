# Fire on the page

goal-9 M2 (2026-12-26), the fire's face on the page: what `/api/state` says,
what the map draws and what the button does. Builds on [[Fire burns down]]
(the M1 rules, `fireReason`, the save window) and [[Map render]] (the layer
order, `buildings(s)`, `tapBuilding`, the name-overlap layout).

## The state fields
- **verified** (PLAN M2): `buildingJSON` carries `burning` — "smoke" or
  "flames", omitted otherwise, **never the tick count** (the page would redraw
  on every tick) — and `ruin` (true, omitted otherwise). The smoke/flames line
  is M1's `Burn`: 1..6 smoke, above it flames; the constant is now
  `sim.FireSmokeTicks` (fire.go), the same line village.go's `Burn` comment says.
- **our build:** `cmd/openemergence/fire_page_test.go` `TestFirePageState`
  (seed 1, 30 days, `fire_burn` 30 / `fire_buckets` 200, `AdminFire` on the
  first finished house): no `burning`/`ruin` before the fire, "smoke" when
  struck, "flames" 10 ticks on, `ruin` true and `burning` gone once it burns
  down. Red before the fields existed (`the struck building burns <nil>`).

## The map
- **verified** (PLAN M2): `buildings(s)` also draws a building that has `ruin`,
  with `art.sprite('ruin')`, its name and `tapBuilding`; the `fireL` container
  sits in `app.stage` after `night` and before `overlay` (fire glows at night),
  `eventMode` 'none' so taps reach the building; each burning building gets a
  sprite labelled `smoke` or `flames` over the roof, `frame(now)` swaps its
  texture every 180 ms, and it empties with the state (rebuilt by `buildings(s)`,
  so a new map clears it). A tap on a burning building begins with `On fire.`;
  `NEWS` matches `^Fire:`, `fought the fire` and `how to build a well`.
- **our build:** the ruin's drawn name comes free from M1's `name()` ("ruin");
  a ruin skips the `houses` map and the scaffold poles (it is no building
  site). `tools/gen_fire_art.py` writes `fire.png` (smoke_0/1, flame_0/1/2,
  ruin 32x32) in the nature palette and adds the frames to `atlas.json`; the
  sheet stays out of `manifest.js` because the nature sheet is not listed
  there either (the atlas is what `art.sprite` reads).
- **our build:** `checks/G9page.sh fire` drives a real chrome-headless-shell
  over CDP at 1280x800 and 390x844 on the check's own save: the real
  `#admin-fire` click, `/api/state` polled every 100 ms, paused over
  `/api/pause` at smoke then flames then ruin (each drawn by sprite label while
  the hour is before 6, the ruin again by day at 16x), a second click while it
  burns refused in `#admin-world-note`, no name overlap, no page errors, a
  picture per phase per size.

## The button
- **verified** (GOAL "How a person uses it", PLAN M2): `#admin-fire` "Start a
  fire" right after `#admin-rain`; it posts the tapped building the way
  `admin-building-demolish` does (`{x,y}`), or `{}` when none is tapped — the
  M1 handler then picks by the world's dice — and a refusal shows in
  `admin-world-note` ("a fire — refused (a fire burns already)" while one burns).
- **our build:** the panel starts closed on both sizes (T3), so the check clicks
  `#adminToggle` first; the script pauses the world before the page loads, so the
  click lands on frozen midnight and the 30-tick burn ruins before hour 6 (the
  click latency of an unfrozen serve put the ruin at 06:00 and the check died
  there twice). A second `{}` click while a fire burns is refused with
  "a fire refused (there is no building that can catch fire)" — `AdminFire(-1)`
  finds no candidate when `w.fire` is on, so its wording is that, not "a fire
  burns already"; the check's 400 is the one page-error the driver lets through.
- **ruled out:** the M1 handler's panic on the dice path was the button's real
  blocker, not the page: `w.Name(-1)` index-out-of-range on every successful
  `{}` (found by `TestFireHandlerDiceNames`, EOF from the httptest server);
  fixed in `cmd/openemergence/fire.go` by naming the building the dice picked.
- Negative control: a /tmp copy with the page's `if (b.burning)` draw block
  removed fails `FAIL desktop: no sprite labelled smoke is drawn` rc 1 — the
  check's label assertions are the load-bearing side.
