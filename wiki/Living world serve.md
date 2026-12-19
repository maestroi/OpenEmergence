# Living world serve

`serve` steps the world itself so `GET /api/state` advances with no client
action (M3a). Before this, `serve` built the world and froze it.

- **verified (GOAL.md L23, reference data)**: at 1× the page runs 2 ticks a
  second (10 game minutes/tick, 144 ticks/day). Implemented as a 500ms
  `time.Ticker` in `stepWorld` (cmd/openemergence/server.go), the only pace
  until M3 adds Pause/Play/speed.
- **verified (our build)**: `stepWorld` + `newHandlerLocked(w, mu)` — the
  handler locks `mu` around `stateOf` so the world is never read mid-tick;
  `TestPacedHandlerAdvances` red (`tick 0 -> 0`) → green; `-race` clean.
  Live: serve `--seed 1 --port 8915`, `/api/state` `tick 2 → 6` over 2s.
  SIGTERM (Ctrl+C proxy) ends both the server and the pace
  (`TestStepWorldStopsOnSignal`); oe-probe's kill waits for the port.
- **verified (our build)**: `web/app.js` is served at `/app.js` and polls
  `/api/state` every 1s. It was **missing** although the previous item
  ("M3a One file, one page") is checked `[x]`: commit 52e3ae0 changed only
  PLAN.md, and `git log --diff-filter=A -- web/app.js` is empty — the inline
  script was still in index.html. This increment moved it out; noted for the
  loop's records, PLAN.md left untouched.
- **verified**: the PLAN item check passes verbatim (oe-probe, port 8913,
  exit 0), but oe-probe runs assertions with plain `sh` (no `set -e`), so its
  mid-script `[ "$a" != "$b" ]` tick comparison never gates the exit status
  (bad-expectation variant also exit 0). The unit test is the real gate.
- **ruled out**: speed control / Pause-Play is M3, not here; `run` is
  unaffected (headless stepping, no ticker).
