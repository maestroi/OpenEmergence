# Panel width and wrapping

The side panel's Pause/Play, speed, Rain and Save controls must stay in one
place: the panel width must not follow its longest line. Related:
[[M3 MVP panel]], [[Phone layout]], [[Plans on the page]], [[Save and load]].

## Facts

- **verified (our build, measured 2026-12-20 in chrome-headless-shell at
  1280×900)**: before the fix, `#panel` had only `min-width: 170px` and its
  flex base was max-content, so the `saved: <path>` line after Save widened
  the panel and squeezed `#mapwrap`: fresh page Pause x=1102 → after Save
  x=873 (229 px); a long feed line did the same. The fix gives `#panel`
  `width: 170px; flex: 0 0 170px; overflow-wrap: anywhere` on desktop
  (phone media query keeps `width: auto; flex: none; align-self: stretch;
  box-sizing: border-box`), so long feed and `saved:` lines wrap inside the
  170 px panel. Item check verbatim: `pause button x before/after Save:
  1102 1102` rc 0; `TestFixPanelControlsStayPut` red first (`x 1102 -> 878`)
  → green. This is a layout/CSS measurement of our own page, not target
  reference data.
- **verified (our build)**: `layoutMap`'s desktop map size `min(vw-200,
  innerHeight)` still matches the 170 px panel + 8 px margins on each side;
  the phone layout tests (`TestM2PhoneCanvasIsWholeMap`,
  `TestM2APhoneLayoutStructure`, `TestFixPhoneMapFitsPageWidth`) stay green.
