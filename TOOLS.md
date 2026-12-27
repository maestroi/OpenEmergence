<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

## Toolchain (detected 2026-12-19; updated once the tree shipped 0.1.0)

- Language: Go. GOAL.md requires Go 1.22+, server standard-library only (no web framework, no database).
  Installed: `go version go1.27.0 linux/amd64` at `/usr/local/go/bin/go`; `gofmt` ships with it.
  `go env`: GOPROXY=https://proxy.golang.org,direct, GOPATH=/home/openloop/go, GOCACHE=~/.cache/go-build.
- Layout (shipped): `cmd/openemergence` (binary, subcommands serve/run/replay),
  `internal/` (simulation, no network or file I/O), `web/` (plain-JS page drawn with the
  vendored PixiJS v8 under `web/vendor/` per GOAL.md's Constraint and PLAN.md's M1a ruling —
  no Node toolchain, no bundler, no CDN at runtime).
  Saves/metrics are JSON. go.mod: module `openemergence`, go 1.22, stdlib only.
- Build: `go build ./...` (go.mod exists at the root).
- Lint/format: `go vet ./...` and `gofmt -l .` (GOAL.md "Done means" requires gofmt + go vet + go test in CI).
- Tests: `go test ./...` (includes the fake OpenAI-compatible HTTP server; never a real model).
- Gate: `./verify.sh` (sh, set -e) runs gofmt → go vet → go build → go test, exits non-zero on any failure.
  With no Go sources it prints a notice and exits 0 (bootstrap state). Acceptance checks (headless runs,
  `replay ok`, browser checks) belong to the plan items / `openloop gate`, NOT in verify.sh.
- Gotchas:
  - `go vet`/`go build`/`go test ./...` fail with "no Go files"/"go.mod not found" on an empty tree —
    verify.sh guards on the presence of .go files for exactly this reason.
  - Determinism is a hard goal: same seed → identical world. Tests must not use wall-clock/real entropy;
    use seeded RNG and localhost fakes only.
  - Never commit build output, binaries, saves or metrics files (.gitignore lists the common
    patterns plus `/openemergence` and `world-save.json`; extend it if new artifacts appear).
  - GOFLAGS is empty; stdlib-only code needs no downloads, but a stray dependency would hit the proxy.

## Project tools

- `tools/oe-probe BIN [args...] -- ASSERTIONS.sh` — replaces the hand-rolled
  start-serve/sleep/curl/parse job: starts BIN (stdout+stderr → a log under
  `/tmp/opencode`), polls `--port P` (default 8080) via `/dev/tcp` until it accepts
  connections (no guessed sleeps; fails fast if BIN dies, 10s cap), exports
  `OE_PROBE_URL` (`http://localhost:P`), `OE_PROBE_LOG` (log path), `OE_PROBE_PID`,
  runs ASSERTIONS.sh with `sh`, kills BIN with SIGTERM (Ctrl+C proxy), waits for the
  port to close, and exits 0 only when the assertions exit 0 (usage errors exit 2).
  Example: `tools/oe-probe ./openemergence serve --seed 1 --port 8940 -- my-check.sh`
- `tools/oe-g5m6b2-sweep.sh SRCDIR BINARY PORT_BASE "OE_NET_A=1 ..." ...` — sweeps the
  safety net's free numbers (NetPolicy knobs) on the M6b rung-2 item's world (seed 1,
  1440 ticks, g5m6 always-idle fixture), configs in parallel on half the cores, one
  `survivors=N starved=M` line per config. The knobs ride env on a SCRATCH copy whose
  `DefaultNetPolicy` was patched to read them (the product keeps fixed defaults); build
  the copy's binary once, then e.g. `sh tools/oe-g5m6b2-sweep.sh /tmp/.../oe-net-sweep
  /tmp/.../oe-net-sweep-bin 9400 "OE_NET_PREV_H=40 OE_NET_PREV_D=8" ...`.
  where `my-check.sh` may `curl -sf "$OE_PROBE_URL/api/state"` and read `"$OE_PROBE_LOG"`.
- `tools/oe-metrics METRICS.json` — prints the per-day ledger of a `run --metrics`
  document (the M1e probes' hand-decode): per day population, storehouse stock
  food/wood/stone/fish, births, deaths with causes, the jobs map and house count;
  then run totals; then a supply-vs-demand row at hunger +1/tick / EatRelief 30
  (144 ticks/day): demand = ceil(pop*144/30) food items, supply = stock.food delta
  + eat actions (day 0 baseline: its own stock). Exits non-zero on a missing/
  malformed file (usage error rc 2). Pinned by `TestOeMetricsTool`.
- `tools/sweep-gogc.sh [BIN] [REPS]` — measures the G6M1 leg-3 shape (200 runs,
  144 ticks, 10 settings × seeds 1-20) serial `--jobs 1` vs parallel `--jobs 4`
  for each GOGC value and prints the wall ratio; the sweep pool's GC target
  (800 in `sweep.go`) was chosen with it (2.24x at Go's default 100 → 3.5x at
  800, quiet window). Run it only when `/proc/pressure/cpu` avg10 is ≈ 0 —
  loadavg misses the box's seconds-long other-session bursts.
- `tools/m1dump [seed] [ticks]` — the M1 death-state probe: runs the stub world
  and at each starved death dumps hunger/health/carry/sleeping/action/job, the
  storehouse stock, the nearest berry bush with berries and its Manhattan
  distance, the nearest water, and the dead villager's last decisions
  (the consultant's next-experiment dump). `tools/m1map [seed]` prints the
  64×64 geography (~ water, # field, o/- bush with/without berries, @ starts).
  `tools/m1ledger [ticks]` prints the per-day storehouse ledger (food/fish
  in from deposits, out to meals/takes). `tools/m1fish` tracks every Fish-
  column change with the actors; `tools/m1carry` prints each villager's
  CarryFish high-water mark. All four M1 economy probes; no test pins them.
- `tools/m1sweep/sweep.py BIN SEEDS [axis=v,v ...]` — ranks the M1 economy
  knob shapes (sim.Economy env overrides) on the 4320-tick runs: the four
  GOAL outcome-1 legs + the day-20 house floor, many combos in parallel on
  half the cores (NOTES 2026-12-22, M1 re-filed session).
- `tools/naturesweep/naturesweep.py BIN SEEDS TICKS VILLAGERS SCALE [--fix name=v,...]
  [--axis name=v,v ...] [--nature N] [--town N]` — plays goal-8 nature worlds
  through the built binary (stub brain) and prints `combo | seed | survivors |
  state`, combos in parallel on half the cores. For choosing a free rule value
  by a target (M6's order: tree_days, plant_below, hen_feed, hen_eggs) and
  confirming the winner on seeds the sweep did not use (goal-8 M5 session).
- `tools/oe-mapshot <app.js> <state.json> [--click <id>] [--clickat <id> <x> <y>] [--tap <x> <y>] [--select <id> <value>] [--reply <url> <json>]` — runs a page
  script headlessly (node `vm` + recording DOM shim, fixed `/api/state`, 3 pumped rAF frames) and
  prints a JSON draw-op summary `{rects, arcs, fillTexts, drawImages, clears, pixi, canvas,
  stageScale}` plus `texts` (id→textContent) and `posts` (every non-`/api/state` fetch). Since the
  M1a rung-1 second half the shim also records the vendored PixiJS draw API
  (`pixi: {graphics, texts, stageChildren}` — the Application's canvas registers as `#map`, so
  `--clickat` still drives DOM clicks); `--tap <x> <y>` hit-tests the Pixi tree (shapes in world
  coordinates, topmost `eventMode`-set object wins — a villager's one-tile `hitArea` Rectangle is
  honoured — the `pointertap` bubbles to ancestors) so PLAN M1b's villager selection and
  empty-ground clear are driven headlessly); `--width/--height` set the shim window the page sizes
  its canvas from (`documentElement.clientWidth`, fallback `innerWidth`), `--page-width <px>` sets
  clientWidth independently of `--width` (models the measured phone-emulation quirk: innerWidth 600
  while the layout viewport is 390), and `canvas{w,h}`/`stageScale` report the M2 map-area sizing;
  `rects`/
  `arcs`/`fillTexts` are fed by whichever API the page draws through. The driver args fire the
  page's recorded click/change handlers (`--clickat` passes `offsetX/offsetY`). The headless proxy
  LESSONS.md demands for render claims ("greps can't see rendering"). Used by
  `TestM3BAppJSDrawsMapHeadless`, `TestM3PanelHeadless`, `TestM4aPanelFeedAndSelectHeadless` and
  `TestM1a2MapDrawnThroughPixi`, the M2 shim tests `TestM2PhoneCanvasIsWholeMap`/`TestM2TapWithinOneTileSelects`.
- `tools/gen_nature_art.py` (goal-8 M7): writes `web/art/roots.png` (the planted/growing/ripe root field frames) and `web/art/nature.png` (sapling, henhouse, henhouse_site) from the palette the existing sheets count; run from the repo root, then regenerate after any edit.
- `tools/gen_fire_art.py` (goal-9 M2): writes `web/art/fire.png` (smoke_0/smoke_1, flame_0/1/2, ruin) in the nature palette and adds the frames to `web/art/atlas.json`; run from the repo root after any edit.
