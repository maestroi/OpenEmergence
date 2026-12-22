# Village panel

Goal-4 M3a: the `#village-panel` in the served page (`web/index.html` empty
section, filled by `web/app.js`).

- **verified (GOAL.md "How a person uses it")**: the panel shows the
  storehouse stock (`food 34 · wood 12 · stone 5 · fish 3`), the population
  with births and deaths so far, and the open construction sites with their
  progress; the feed shows `Mira proposes a house by the river — the Kiran
  family sleeps outside (model)`, `house finished`, `Ana and Oskar have a
  child: Lio`, `Tomas died: starved`.
- **verified (our build)**: `renderVillage(s)` in `web/app.js` (called from
  `poll()`) reads the top-level `village` block of `/api/state` (the M1a
  contract, unchanged — no ARCHITECTURE.md edit needed): stock line,
  `population N · births N · deaths N · N sleeping outside`, and one
  `house site at x,y — N% built, need wood W, stone S` line per open site
  (`progress` is the server's banked-work percent). Proven headlessly:
  `node tools/oe-mapshot web/app.js checks/fixtures/g4-m3a.json` — panel
  text `food 34 · wood 12 · stone 5 · fish 3` + births line + site line,
  feed carries the proposal line; `TestM3aVillagePanelHeadless` pins the
  same surface (seen red pre-implementation: `village-panel … got ""`;
  negative control — separator removed → check rc 1).
- **the fixture**: `checks/fixtures/g4-m3a.json` is a real seed-1
  `/api/state` payload (captured from `serve`, 20 villagers, tick 0) with
  its `village`/`feed`/`deaths` sections set to GOAL's example values —
  test data per PLAN's fixtures ruling, not a golden of this build's
  output. `renderFeed` strips the trailing `(model)`/`(stub)` source mark
  from displayed lines, so the proposal line reads without it and still
  contains `proposes`.
- **verified (loop run 2026-12-21)**: PLAN.md's M3a `(check: …)` record was
  missing the jq program's closing `'` (line ended `proposes")))` where the
  M3b sibling ends `'))')`); the loop's `(check:` → matching-paren extraction
  produced an unterminated single-quoted string — `sh: 1: Syntax error:
  Unterminated quoted string`. Repaired in acec4a8 (record fix only, deliver
  untouched at d355e33); re-extraction (paren-matched, wrapped lines joined)
  runs `true` rc 0, byte-matching the CHECKS.md bullet.
- **ruled out (scope)**: buildings/sites drawn on the map with atlas sprites
  are M3b; the villager list (`#villager-list`) stayed empty until M4 —
  filled 2026-12-21, see [[Villager list]].
  The `#village-panel::before { content:"Village" }` CSS label is a
  pseudo-element — the oe-mapshot shim reads `textContent`, so the label
  never appears in `texts` (harmless; the section's aria-label covers it).