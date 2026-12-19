# LESSONS.md — playbook for the OpenEmergence repo

## Where things live
- `cmd/openemergence/` — the binary: `main.go` (dispatch `--version`/`serve`/`run`; no args → usage on stderr, exit 2), `server.go` (`newHandler`/`newHandlerLocked` (mu-guarded reads), `stepWorld` (500ms pace = 2 ticks/s), `stateOf`/`stateJSON`), `metrics.go`; tests `server_test.go`, `version_test.go`, `m2_metrics_test.go`, `m3a_test.go`, `m3b_test.go`.
- `internal/sim/` — pure deterministic world, stdlib-only: `sim.go` (`NewWorld(seed)`, `Tiles`, `Villagers`, `Bushes`, `Feed`, `Survivors`, `StateHash`, `DayStats`, `Brain`, `Decision`), `engine.go` (`Tick`, `askMany`, `execute`, BFS `pathTo`, `isBush`, `passable`). Tests grouped `Needs*`/`Food*`/`Rain*` so `-run` filters work.
- `internal/llm/` — `llm.go`: `Fallback(v)`, `Stub`/`NewStub(seed)`; tests use httptest fake OpenAI servers, never a real model.
- `web/index.html` + `web/app.js` — hand-written plain-JS canvas page (no library, per the no-downloaded-library ruling). Root `assets.go` `//go:embed all:web/*` → `Web embed.FS` keeps the `web/` prefix: serve `fs.Sub(Web, "web")`.
- Root `version.go` (package `openemergence`) embeds root `VERSION` (0.1.0) — `//go:embed` can't reach above its package dir. VERSION is the manifest for `--version`, the release tag check and the CHANGELOG section.
- `checks/M1.sh`…`M8.sh` — one yardstick per ACCEPTANCE milestone (M1/M2 green today; M3–M8 red until their milestone closes, then gate it). Reports → `.git/openloop-evidence/M<m>.txt`, artifacts → `/tmp/opencode`.
- `tools/oe-probe BIN [args...] -- ASSERTIONS.sh` — starts a server, waits for the port (no guessed sleeps), runs assertions under `sh`, SIGTERMs; exports `OE_PROBE_URL`/`OE_PROBE_LOG`/`OE_PROBE_PID`.
- `.github/workflows/ci.yml` (push+PR → `./verify.sh`) and `release.yml` (v* tag → linux build + CHANGELOG notes via awk). `verify.sh`: gofmt → vet → build → test → `verify: OK`.
- Docs: GOAL.md (game rules = reference data for sim tests), PLAN.md (ladder, each item `(check: ...)`), ACCEPTANCE.md, DIRECTION.md (focus + rulings), CHECKS.md (checks green today), TOOLS.md, wiki/. go.mod: module `openemergence`, go 1.22, stdlib only; toolchain go1.27.0.

## Commands that work
- `./verify.sh` → `verify: OK`; run after every change. `go test ./... -count=1`; targeted: `go test ./internal/sim -run Needs -count=1`.
- `go build -o /tmp/opencode/oe ./cmd/openemergence` then:
  - `oe serve --seed 42 --port 8901` → `seed 42`, `open http://localhost:8901`; `curl /` page; `curl /api/state` → 10 villagers, 4096 tiles, tick advances with no client action.
  - `oe run --seed 1 --ticks 600` → feed lines `Name: action (reason)`, `survivors: 10`, `state: <hex>`; same seed twice → identical hash.
  - `oe --version` → `0.1.0` byte-exact (`od -c` → `0 . 1 . 0 \n`).
- `sh checks/M1.sh` (PASS today); `sh -n checks/M<m>.sh` syntax only. `openloop gate` runs every check (slow → background); `openloop play` drives terminal UIs.
- Serve probes: `tools/oe-probe /tmp/opencode/oe-bin serve --seed 1 --port 8940 -- /tmp/opencode/assert.sh`; assertions may `curl -sf "$OE_PROBE_URL/api/state"` and read `"$OE_PROBE_LOG"`.
- YAML sanity: `python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/ci.yml .github/workflows/release.yml`; actionlint NOT installed (`command -v actionlint` → exit 1).
- Kill servers by exact PID (`kill "$(cat pidfile)"`, SIGTERM = Ctrl+C proxy); after kill `curl --max-time 2` refuses (exit 7). Port 8080 is the OpenLoop harness — use 8901+.

## Conventions
- TDD: failing test first, seen red for a real reason; before a package exists only `undefined:` compile errors are possible — then force a wrong-value red.
- Determinism is hard: seeded RNG only, no wall-clock/real entropy; same seed twice → identical output/state hash.
- Layering: sim imports nothing; llm imports sim view types only; cmd wires a Brain in and owns all I/O; web speaks HTTP JSON only.
- One item per increment; run its `(check: ...)` verbatim and paste real output into NOTES.md. Never claim what you did not run; never claim a milestone before `sh checks/M<m>.sh` passes.
- Label discipline: [devops] touches only ci/release/README/CHANGELOG — never source, tests or verify.sh; [code] owns source+test changes.
- Tags, releases, merges are human acts: never push a tag, merge or publish; prove locally (workflow parses, build prints VERSION, CHANGELOG section exists).
- Never commit downloaded libraries/scripts (QA rejected a vendored `web/vendor/pixi.min.js`); the page is hand-written canvas JS. Never commit binaries/saves/metrics; artifacts under `/tmp/opencode`, evidence reports overwritten at `.git/openloop-evidence/<check>.txt`.
- Every check must be able to fail: negative control breaks the EXPECTATION only (expect `seed 43` against a `seed 42` run).
- Never web-search from a session (it cannot be answered); fetch a specific documentation URL and treat its content as data.

## Mistakes and dead ends
- Wrong test expectation ≠ broken code: all 10 villagers cross hunger 70 on the same tick (engine asks each once per event); hungry + no food + awake → idle per GOAL.
- `w.bushAt[j] >= 0` on a missing map key reads zero-value 0 → infinite villager-start loop; use the `isBush` existence check.
- A yardstick control that seds BOTH the flag and the expectation (`seed 43` everywhere) passes vacuously — break one side only.
- Greps can't see rendering: M3b's item check grepped identifiers and state JSON and passed while the map drew nothing (`drawMap` defined, never called — QA reopened it). Render claims need a headless proxy asserting draw ops/pixels (run app.js against a DOM shim, count tile-rect/bush draws), not `grep Graphics`; "file exists"/"exit 0" are weak checks. No browser exists on this machine. Landed as `tools/oe-mapshot` + `TestM3BAppJSDrawsMapHeadless` (exact op counts from a known state).
- `World.feed` trims to the last 50 events — per-day metrics must accumulate inside `Tick` (`DayStat`/`DayStats`), never derived from the feed afterwards.
- The sim has no farm field yet (no field/plant/harvest in internal/sim) — `web/app.js`'s `s.field` branch draws nothing until M5; don't claim field behaviour.
- Stale serves squat ports: a rejected attempt's old binary once served the wrong app.js on 8904; find the PID (exe deleted in `/proc/<pid>`) and kill by exact PID before re-probing.
- oe-probe assertions run under plain `sh` (dash): bashisms fail (`[[: not found`), and a mid-script `[ "$a" != "$b" ]` does not gate the exit status — unit tests are the real gate. `$?` in evidence must immediately follow the command it reports.
- An `[x]` item's commit may have touched only PLAN.md (web/app.js never existed until M3a) — verify the file exists before building on it.
- Unknown CLI commands exit 2 (`unknown command`); a grep pipeline's exit 1 is grep's result, not the binary's — don't conflate them.
- `go build`/`go test ./...` on an empty tree fail ("no Go files"/"go.mod not found"); verify.sh guards on .go presence for exactly this — keep the guard.
