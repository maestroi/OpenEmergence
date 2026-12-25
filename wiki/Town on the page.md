# Town on the page

Goal-7 M7: what the served page shows once a village is a town.

## The state (GOAL "How a person uses it")
- `GET /api/state` carries `village.tools` (tools in store) and per-villager
  `tool` (bool) — cmd `server.go` `stateOf`, **verified** against GOAL.md
  ("The top bar shows the tools in store beside food, wood and stone. Tapping
  a villager shows whether they have a tool.").
- The feed tells of the first pit (`The quarry pit is finished.`, counted off
  the finished pits — the count rides the buildings, so replay-safe), the town
  (already since M2, `The %s is now a %s!`) and the first tool (`The first
  tool is made.`, off a transient `toolSeen` flag — display only, never saved
  or hashed; a world loaded after its first tool can say it again when a new
  one is made). **verified** in GOAL "How a person uses it" (the feed's three
  big moments); the wording is this project's choice.

## The drawing
- The pit and the workshop draw from `web/art/towns.png` (frames
  `quarry_pit`, `workshop`, `quarry_pit_site`, `workshop_site`, 32x32 each)
  in the atlas style of `stone.png` — dark outline `#392b40`, wood
  `#dc9150`/`#b6693f`, stone `#8b8f9c`/`#c3c6cc`, slate roof
  `#6d87a3`/`#9db4c8`, grass `#436646` (**verified** palette: counted off the
  existing sheets). The pit is an open hole with a stone rim, a wooden
  headframe and a plank bridge; the workshop has a slate roof, a chimney, a
  hammer sign over the door and a stone base — both easy to tell from a house
  (GOAL "Conventions": new drawings follow the atlas style).
- `buildings()` draws each building's own name (`nameOf`), so "stone house"
  and "big storehouse" ride the map too (GOAL outcome 8). **verified**:
  cmd `TestG7PageState` + `checks/G7page.sh` assert the texts on a saved
  town (our build).
- A tap on the pit/workshop sets `#why` from `Name` + `Gives` + `Why`;
  `Gives` gained the workshop case (`Makes tools from wood and stone.`).
- The top bar shows the tools item beside the stone once the village has a
  workshop or a tool; the villager panel says `has a tool` (`renderSel`).

## The yardstick
- `checks/G7page.sh`: seed 512 saved at day 90 (M6: town by day 79; measured
  pit tick 4531, first tool tick 11588 — our build), served paused, real
  chrome-headless-shell over CDP at 1280x800 and 390x844: top bar `tools N`,
  the four map names, real taps answering `Quarry pit. Stone, every 10
  ticks. …` / `Workshop. Makes tools from wood and stone. …`, a real row
  click opening `has a tool`, no page errors, a picture per size read back by
  python. Negative control seen: tools item removed → `FAIL desktop: the top
  bar does not show the tools` rc 1.
- Trap found: the camera starts zoomed in (stage scale 2), so building taps
  need the page's real **fit** click first; and on the phone the map scales
  to ~0.36, so tap points must come from the sprite's `toGlobal`, not
  screen-pixel offsets (a -16px offset landed on the farm plot). Related:
  [[Quarry pit]], [[Tools and the toolmaker]], [[Town stage]], [[M6 village
  yardstick]].