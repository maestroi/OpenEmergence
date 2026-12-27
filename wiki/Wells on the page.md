# Wells on the page

Goal-9 M13 (wells on the page, `checks/G9page.sh well`). Status: **built**
(commit cc23252): `renderSel` shows `Knows · how to build a well` under the
job for a villager with `knows`, and the check's mode `well` passes. Related:
[[The village builds wells]], [[Somebody thinks of it]], [[Knowledge lives in
people]], [[Fire on the page]], [[Fire in the report]].

- **verified (our build)**: the save recipe is GOAL outcome 4's calibration —
  seed 1, a rules file setting only `disasters` 2, 200 days has 3 finished
  wells and 33 knowers (`run --save`, read back with python). The old recipe
  (`disasters` 3 + `fire_chance` 300) stays ruled out: it goes extinct on seed
  1 with no well at 100/200/300 days (NOTES 2026-12-26).
- **verified (our build)**: at `disasters` 2 with the defaults a started fire
  is usually fought out (measured: "the fire … is out, 11-17 people carried
  water"); a ruin and a burning building coexist only when the fire spreads
  (one building burns down while another is alight). The check therefore keeps
  starting fires until one view holds `well`, `ruin` and `smoke`/`flames`
  together, by day (hour 6-22) and at night (hour 22-6); ruins stand several
  days (`ruin_days` 3 + clearing), so later fires give the frame.
- **verified (our build)**: a mature village never opens a building site of its
  own — `lacks()` is "" at day 200 and four adults stood outside for 100 days
  with `sites` empty (a scratch sim probe; homeless adults are reabsorbed). The
  `house_site` crop therefore comes from the same seed and rules at 14 days,
  where one house site stands; the check serves that world paused for the
  picture.
- **verified (our build)**: villagers in bed (hour 22-6) are not drawn
  (`arrangeVillagers` hides them), so the knower tap needs the day; a click on
  a villager's feet can miss his hit box (the body sits above), and a click on
  an overlapping neighbour selects the neighbour — the check taps the body and
  picks a villager alone on his tile.
- **verified (our build)**: a tap can select a neighbour even on the body tap
  (gate fail: tapping Ftupu selected Dkemu, whose panel names Ftupu in
  `Family · Ftupu (partner`), so `tapV`'s old `sel.includes(v.name)` passed the
  wrong person and the Knows assertion then failed nondeterministically. `tapV`
  now requires the page's `selected` id (a top-level `let` in app.js, readable
  through CDP `Runtime.evaluate`) to equal the tapped villager's id AND `#sel`
  to start with the tapped name — only his own panel does — retrying the
  jittered taps (commit 9e3e7a6). Two fresh `sh checks/G9page.sh well` runs
  pass, rejecting neighbour and empty mis-selections en route (run 1:
  Ltete→Fuso `selId:63`, Bkena→Ltete `selId:2`; run 2: `selId:null`).
- **verified (our build)**: the five sprite crops (well, ruin, smoke, flames,
  house_site) are told apart at both sizes — measured pair differences
  0.46-0.85 of pixels, and looked at: grey stone ring with blue water and red
  roof, dark broken walls, grey puffs, orange flames, wooden scaffold.
