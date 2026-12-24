# Phone layout

Goal-2 M2/M2a: the page on a phone (<700 CSS px) — map fills the width at top, one controls row
under it, then selected villager, then feed; no sideways scrolling; buttons ≥44 CSS px. At
1280×800 the desktop layout: map left, panel right.

- **verified (PR #5 merged 2026-12-21, our build)**: the merged spectator UI restructures both
  layouts — header (time/controls/camera/Inspector) above a camera-view map (phone zoom 1 centred
  on world 512,512; desktop zoom 2); selection + feed + model panel live in the `#panel` inspector
  tabs (Villager/Feed/Villagers, closed by default, `#pace` hidden ≤850px); the desktop right rail
  is `#village-shell` (empty until goal-4 M3a). `checks/M2.sh` re-recorded the same day: visible
  buttons ≥44 (hidden inspector buttons excluded), controls-above-map order, camera-mapped taps,
  `#village-shell` right — `sh checks/M2.sh` PASS. The old "map/controls/sel/feed column, every
  button ≥44, panel-right" claims below describe the pre-merge page.

- **verified**: `web/index.html` carries `<meta name="viewport" content="width=device-width,
  initial-scale=1">` (GOAL.md's exact string) and an `@media (max-width: 699px)` block: `#layout`
  column, `#panel` `align-self: stretch` (width:100% + 8px margin overflowed by 8px — scrollWidth
  398 > 390, measured in headless chromium), `#controls` flex row, buttons/selects `min-height:
  44px`.
- **verified (our build)**: checks/M2.sh's old desktop assertion `panel.x >= canvas.right - 40`
  was false on the pre-M2 HEAD because `resizeTo: window` made the canvas span the full viewport
  (panel x=1102, canvas 0..1280) — **ruled out** as a CSS problem: it was the canvas sizing (fix
  below).
- **verified (our build, 2026-12-19)**: M2 fix in `web/app.js` — `layoutMap()` drops
  `resizeTo: window` and sizes the canvas to a square map area (phone: `innerWidth`; desktop:
  `min(innerWidth-200, innerHeight)`), scales the stage `side/512` so the whole map fills it, and
  re-runs on window resize; villager sprites carry a one-tile `PIXI.Rectangle` hitArea (GOAL L8:
  "a tap within one tile of a villager counts"); names render at 11 screen px via
  `anchor(0.5,1)` + `fontSize/mapScale`. `sh checks/M2.sh` → PASS (real playwright chromium:
  390×844 tap selects/clears, 1280×800 map-left/panel-right); headless shim tests
  `TestM2PhoneCanvasIsWholeMap`/`TestM2DesktopCanvasFitsMapArea`/`TestM2TapWithinOneTileSelects`
  (red before the fix: canvas 512², tap 87.8,84 fell through to the ground target).
- The tap math in checks/M2.sh (`tile = canvas.width/64`) only lands on the right tile when the
  canvas is exactly the map — a square canvas the size of the map area is what makes phone taps
  work; that is why the canvas is not the full viewport.
- **verified (our build, 2026-12-19)**: phone-emulation quirk — with `Emulation.setDeviceMetricsOverride`
  {390×844, dsf 2, mobile} set before navigate, headless chromium intermittently reported
  `window.innerWidth` **600** while the page's own `documentElement.clientWidth`/`visualViewport.width`
  were 390; the canvas sized from innerWidth overflowed (`#mapwrap` fits its content under
  `align-items: flex-start` → scrollWidth 600 > 390, sideways scroll). Fix: `layoutMap` sizes from
  `document.documentElement.clientWidth` (fallback innerWidth) and the phone media query adds
  `#mapwrap{align-self:stretch}`. Item check rc 0; `TestFixPhoneMapFitsPageWidth` (oe-mapshot
  `--page-width`) red-before/green-after; post-fix CDP: docSW 390, canvas 390 CSS px @dpr 2.

- **verified (our build, 2026-12-24)**: the phone control row hit-tests — `#rain`/`#save` live in
  the `#more` menu, which on phone rendered under the zoom cluster/map (untappable; `elementFromPoint`
  at their centres hit −/Fit/+ and the map). Fix: `app.js placePhoneControls()` (clientWidth<700,
  shim-safe) moves them into `#controls` before `#camera` on phone (back into `#menu` on desktop,
  `#more` hidden), the phone header is `height:auto` with the row wrapping to two 44px rows and
  `--header-h` exported for the fixed `#admin` top. The check's label filter also matched hidden
  admin buttons labelled "Rain"/"Save" (display:none → zero rect, never hit-testable) — renamed
  "Rain 1 day"/"Save as" (ids unchanged). `TestG6FixPhoneControlsHitTestThemselves` red-before/
  green-after; item check `HITTEST Pause=true,Rain=true,Save=true`.

Related: [[Map render]], [[Event feed and selection]], [[Checks yardstick]], [[Save confirmation]].
