# Phone layout

Goal-2 M2/M2a: the page on a phone (<700 CSS px) — map fills the width at top, one controls row
under it, then selected villager, then feed; no sideways scrolling; buttons ≥44 CSS px.

- **verified**: `web/index.html` carries `<meta name="viewport" content="width=device-width, initial-scale=1">` (GOAL.md's exact string) and an `@media (max-width: 699px)` block: `#layout` column, `#panel` `align-self: stretch` (width:100% + 8px margin overflowed by 8px — scrollWidth 398 > 390, measured in headless chromium), `#controls` flex row, buttons/selects `min-height: 44px`.
- **verified (our build)**: M2a item check verbatim exits 0 at 390×844 (scrollWidth ≤ innerWidth, every button ≥44px measured); `TestM2APhoneLayoutStructure` red before, green after; desktop 1280×800 screenshot pixel-identical to HEAD (`#controls{display:contents}` keeps the desktop box tree unchanged); `checks/M1.sh` still PASS, `./verify.sh` OK.
- **verified (our build)**: checks/M2.sh's desktop assertion `panel.x >= canvas.right - 40` is false even on un-modified HEAD (canvas `resizeTo: window` spans 1280px; panel x=1102, width 170) — pre-existing, not caused by M2a.
- **theory**: M2 must size the canvas to the map area (e.g. `resizeTo` the mapwrap element / scale the map to canvas width) so the whole map is visible at 390px and the tap math `cr.width/64` in checks/M2.sh lands on the right tile; M2a deliberately shipped structure only.
