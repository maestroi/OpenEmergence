# M3 MVP panel

M3: the side panel (day + time of day, Pause/Play, speed 1×/4×/16×) and the
server controls behind it. Before this, `serve` had one fixed 500ms pace and
the page had no panel.

- **verified (GOAL.md L7/L23, reference data)**: the side panel shows the day
  and time of day, a Pause/Play button and a speed selector (1×, 4×, 16×);
  the server runs 2 ticks/s at 1× (32 at 16×). Rain/Save buttons and the feed
  are later items (M5a/M5b/M4a), not M3.
- **verified (our build)**: `cmd/openemergence/server.go` gained `paceCtrl`
  (paused + speed under its own mutex), `stepWorldPaced` (ticker reset to
  base/speed, ticks held while paused) and POST `/api/pause`, `/api/play`,
  `/api/speed` (body accepted as JSON `{"speed":N}`, form `speed=N` or bare
  N — the order `checks/M3.sh` tries; anything but 1|4|16 → 400).
  `TestM3PausePlaySpeedControls` red (`paused world kept ticking: 0 -> 2`)
  → green; `TestM3PanelMarkupServed` + `TestM3PanelHeadless` (oe-mapshot
  `--click pause --select speed 16`: clock shows the state's day/time, the
  click POSTs `/api/pause`, the select POSTs `/api/speed` with 16) red → green.
- **verified (repo grep)**: `checks/M3.sh`'s vendor×2 + `grep -q PIXI`
  assertions rewritten per the PLAN ruling to the hand-written-canvas premise
  (no `web/vendor/`, no `PIXI`, no `http` in served files; Graphics/Text/
  api/state kept). The rewritten check was seen to fail on a sabotaged pace
  (500ms → 5s → `FAIL: 1x pacing not ~2 ticks/s`) and passes on the real tree.
- **ruled out**: no browser exists on this machine (DIRECTION ruling), so the
  panel is proven headlessly (oe-mapshot drive + markup grep); a real `[ux]`
  play is the next item.
- **verified (our build, 2026-12-24 fix)**: pause-state reload desync (needs
  play 2026-12-24: server pause survived reload, fresh page showed "Pause"
  over a frozen world, first click only relabelled) is fixed — `/api/state`
  carries top-level `paused` (from `paceCtrl`, server.go) and `web/app.js`
  `poll()` sets the `#pause` label/class from `s.paused` every poll, so a
  fresh page over a paused world starts as "Play" and one click resumes.
  Tests: `g6_fix_pause_state_test.go` (state field + oe-mapshot label sync,
  red first); item check (chrome-headless-shell dump-dom) rc 0.

