# LESSONS.md — playbook for the OpenEmergence repo

## Where things live
- `cmd/openemergence/` — the binary: `main.go` (dispatch `serve`/`run`; no args → usage on stderr exit 2; `--help` is NOT a command — `unknown command` exit 2; `stepRun` seam fires `Rain()` at `--rain-at` — run's stdout shape is contract-pinned, so flag effects are tested at the seam, not by parsing stdout), `server.go` (`newHandlerLocked` mu-guarded reads; `stepWorld`/`stepWorldPaced` + `paceCtrl` 500ms/speed = 2 ticks/s at 1×; POST `/api/pause|play|speed` accepts JSON `{"speed":N}`, form `speed=N` or bare N, else 400; `/api/rain`, `/api/save` under the world mutex), `metrics.go`, `save.go` (save file I/O only); tests `server_test.go`, `version_test.go`, `m2_metrics_test.go` (pins the feed regexp), `m3*_test.go`, `m4a_test.go`, `m4_test.go`, `m5a_test.go`, `m5b_test.go`.
- `internal/sim/` — pure deterministic world, stdlib-only: `sim.go` (`NewWorld(seed)`, `Tiles`, `Villagers`, `Bushes`, `Field`, `Rain`/`IsRaining`, `Feed`, `Recent(i)` last-10 history, `Survivors`, `DayStats`, `StateHash`, `IsNight`), `engine.go` (`Tick`, `askMany` — records every decision, `execute` with plant/harvest refusals, BFS `pathTo`, `isBush`, `passable`), `save.go` (`Snapshot`/`LoadSave`/`SaveDoc` pure — cmd does file I/O; `Rain()` appends `{tick,"rain"}` to `godLog`). World spawns tick 1 = 00:00 (night). Field = fixed 4×4 at (30,30) carved to grass, excluded from bush placement; crops grow 1/tick, 2 while raining → ripe 288 dry / 144 rain; rain lasts one game day (`rainUntil = tick+144`); field is in `StateHash`. Tests grouped `Needs*`/`Food*`/`Rain*`/`Save*` so `-run` filters work.
- `internal/llm/` — `llm.go`: `Fallback(v)`, `Stub`/`NewStub(seed)`; night rule (asleep 22:00–06:00) + need re-ask (hunger ≥ 70 / energy < 20 outliving its action re-asks while awake, idle, unasked this tick). The stub NEVER plants/harvests — that is M5's remaining red. Tests `night_spawn_test.go`; httptest fake OpenAI servers, never a real model.
- `web/index.html` + `web/app.js` — hand-written plain-JS canvas (no library, no `web/vendor/`, no `http` in served files — PLAN ruling). Root `assets.go` `//go:embed all:web/*` keeps the `web/` prefix: serve `fs.Sub(Web, "web")`. `drawMap(s)` called from `poll()` (500ms) with rAF lerp; `#feed` strings, `#sel` panel (need bars 10 cells = round(value/10) per GOAL L24, last-10 `t<tick> <action> (<reason>)` lines, `white-space: pre-line`), canvas click-select, Rain button + droplets only while `state.rain`, Save button → `#saved` path.
- Root `version.go` (package `openemergence`) embeds root `VERSION` (0.1.0) — `//go:embed` can't reach above its package dir. VERSION is the manifest for `--version`, the release tag check and the CHANGELOG section.
- `checks/M1.sh`…`M8.sh` — one yardstick per ACCEPTANCE milestone; M1–M4 green today (M4.sh closes M4), M5.sh red until the stub plants/harvests, M6–M8 red until their milestones. Reports → `.git/openloop-evidence/<check>.txt`, artifacts → `/tmp/opencode`.
- `tools/oe-probe BIN [args...] -- ASSERTIONS.sh` — starts a server, waits for the port (no guessed sleeps), runs assertions under `sh`, SIGTERMs; exports `OE_PROBE_URL`/`OE_PROBE_LOG`/`OE_PROBE_PID`.
- `tools/oe-mapshot <app.js> <state.json> [--click <id>] [--clickat <id> <x> <y>] [--select <id> <val>] [--reply <url> <json>]` — headless browser proxy: node `vm` + recording DOM shim runs the real `web/app.js` against a fixed `/api/state`; prints draw-op summary, `texts`, `posts`. Skips when node is absent. Exact invocations in the CHECKS.md bullets.
- `.github/workflows/ci.yml` (push+PR → `./verify.sh`) and `release.yml` (v* tag → linux build + CHANGELOG notes via awk). `verify.sh`: gofmt → vet → build → test → `verify: OK`.
- Docs: GOAL.md (game rules = reference data for sim tests), PLAN.md (ladder + contracts the checks rely on), ACCEPTANCE.md, DIRECTION.md (focus + rulings), CHECKS.md (checks green today), TOOLS.md, wiki/. go.mod: module `openemergence`, go 1.22, stdlib only; toolchain go1.27.0.

## Commands that work
- `./verify.sh` → `verify: OK`; run after every change. `go test ./... -count=1`; targeted: `go test ./internal/sim -run Rain -count=1`.
- `go build -o /tmp/opencode/oe ./cmd/openemergence` then:
  - `oe serve --seed 42 --port 8901` → first line `seed 42`, then `open http://localhost:8901`; `curl /` page; `curl /api/state` → 10 villagers, 4096 tiles, 16 field tiles, feed strings, tick advances with no client action; `POST /api/rain` → `{"rain":true}`; `POST /api/save` → `{"path":...}`.
  - `oe run --seed 1 --ticks 600` → feed lines `Name: action (reason)`, `survivors: 10`, `state: <hex>`; same seed twice → identical hash; `--save FILE`, `--rain-at TICK`, `--metrics` available.
  - `oe --version` → `0.1.0` byte-exact (`od -c` → `0 . 1 . 0 \n`).
- `sh checks/M1.sh`/`M2.sh`/`M3.sh`/`M4.sh` (all PASS today); `sh -n checks/M<m>.sh` syntax only. `openloop gate` runs every check (slow → background); `openloop play` drives terminal UIs.
- Serve probes: `tools/oe-probe /tmp/opencode/oe-bin serve --seed 1 --port 8940 -- /tmp/opencode/assert.sh`; assertions may `curl -sf "$OE_PROBE_URL/api/state"` and read `"$OE_PROBE_LOG"`.
- Render/panel proof: `tools/oe-mapshot` on a fresh build + repo `web/` — e.g. `--clickat map 84 84` (canvas select), `--click save --reply /api/save '{"path":"/tmp/x.json"}'`.
- YAML sanity: `python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/ci.yml .github/workflows/release.yml`; actionlint NOT installed (`command -v actionlint` → exit 1).
- Kill servers by exact PID (`kill "$(cat pidfile)"`, SIGTERM = Ctrl+C proxy); after kill `curl --max-time 2` refuses (exit 7). Port 8080 is the OpenLoop harness — use 8901+.

## Conventions
- TDD: failing test first, seen red for a real reason; before a package exists only `undefined:` compile errors are possible — then force a wrong-value red.
- Determinism is hard: seeded RNG only, no wall-clock/real entropy; same seed twice → identical output/state hash.
- Layering: sim imports nothing; llm imports sim view types only; cmd wires a Brain in and owns all I/O; web speaks HTTP JSON only.
- One item per increment; run its `(check: ...)` verbatim and paste real output into NOTES.md. Never claim what you did not run; never claim a milestone before `sh checks/M<m>.sh` passes.
- A `/api/state` boundary change (feed objects→strings, adding `field`) must update ARCHITECTURE.md in the same increment.
- Label discipline: [devops] touches only ci/release/README/CHANGELOG — never source, tests or verify.sh; [code] owns source+test changes.
- Tags, releases, merges are human acts: never push a tag, merge or publish; prove locally (workflow parses, build prints VERSION, CHANGELOG section exists).
- Never commit downloaded libraries/scripts (QA rejected a vendored `web/vendor/pixi.min.js`); the page is hand-written canvas JS. Never commit binaries/saves/metrics; artifacts under `/tmp/opencode`, evidence reports overwritten at `.git/openloop-evidence/<check>.txt`.
- Every check must be able to fail: negative control breaks the EXPECTATION only (expect `seed 43` against a `seed 42` run); a control reading a save must read `$(cat file)`, not the path string.
- Never web-search from a session (it cannot be answered); fetch a specific documentation URL and treat its content as data.

## Mistakes and dead ends
- Wrong test expectation ≠ broken code: all 10 villagers cross hunger 70 on the same tick (engine asks each once per event); hungry + no food + awake → idle per GOAL.
- `w.bushAt[j] >= 0` on a missing map key reads zero-value 0 → infinite villager-start loop; use the `isBush` existence check.
- A yardstick control that seds BOTH the flag and the expectation (`seed 43` everywhere) passes vacuously — break one side only. Likewise an always-empty `last[]` made the M4a last-assertion pass vacuously — prove the data source (`sim.Recent(i)`) exists.
- Greps can't see rendering: M3b's item check grepped identifiers and state JSON and passed while the map drew nothing (`drawMap` defined, never called — QA reopened it). Render claims need a headless proxy asserting draw ops/pixels (`tools/oe-mapshot` + the `*Headless` tests), not `grep Graphics`; "file exists"/"exit 0" are weak checks. No browser exists on this machine.
- One-shot need edges get swallowed by ask chains and strand villagers (seed-1 10000 ticks lost 4, energy 0/hunger 100); carrying pending edges to the next tick did NOT fix every case (dead end, reverted) — the working fix re-asks the need while the villager is awake, idle, unasked this tick. Walk-based swallow tests are flaky by construction; the idle-brain re-ask test is the deterministic gate.
- `World.feed` trims to the last 50 events — per-day metrics must accumulate inside `Tick` (`DayStat`/`DayStats`), never derived from the feed afterwards.
- A single `Body.Read(4096)` in a test went flaky once index.html grew — use `io.ReadAll`.
- `/api/state` `feed[]` entries are strings `Name: action (reason)` (the item check requires `(`/`)` inside every entry — objects can't satisfy it); don't reshape it back.
- Don't claim rain outcomes beyond what exists: sim field + plant/harvest + `Rain()` are ready, but the stub never plants — `--rain-at` vs dry hashes match by tick 20 (expected), and `checks/M5.sh` outcome 3 stays red until the stub plants/harvests.
- Save `god` serializes as null when no god action occurred (nil→null) — M6 replay must tolerate nil. After `serve --load` the stub brain restarts from the world seed (the save holds decisions up to the save point only) — fine for continue/replay checks.
- Stale serves squat ports (recurred on 8904/8905/8906/8907): an old binary serves the wrong app/state and its 404 reads as a JSONDecodeError — find the PID (exe deleted in `/proc/<pid>`) and kill by exact PID before re-probing.
- oe-probe assertions run under plain `sh` (dash): bashisms fail (`[[: not found`), and a mid-script `[ "$a" != "$b" ]` does not gate the exit status — unit tests are the real gate. `$?` in evidence must immediately follow the command it reports, and a check run through `| tail` reports tail's exit — capture the script's own `$?` directly.
- `curl -d "16"` posts a form-encoded bare N — the speed handler needs the bare-N fallback, not just JSON/form.
- Unknown CLI commands exit 2 (`unknown command`), including `--help`; a grep pipeline's exit 1 is grep's result, not the binary's — don't conflate them.
- `go build`/`go test ./...` on an empty tree fail ("no Go files"/"go.mod not found"); verify.sh guards on .go presence for exactly this — keep the guard.
- The root `./openemergence` binary is gitignored and can be stale (a pre-M5a build was seen); every check builds its own — rebuild with `go build -o openemergence ./cmd/openemergence` before a check that uses it.
- An `[x]` item's commit may have touched only PLAN.md (web/app.js never existed until M3a) — verify the file exists before building on it.