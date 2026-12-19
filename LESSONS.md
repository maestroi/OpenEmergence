# LESSONS.md — playbook for the OpenEmergence repo

## Where things live
- `cmd/openemergence/` — the binary: `main.go` (dispatch `--version`/`serve`/`run`; `run(args)`, `serve(args)`; no args → usage on stderr, exit 2), `server.go` (`newHandler(w *sim.World)`, `stateOf`, `stateJSON`/`villagerJSON`/`feedJSON`), tests `server_test.go`, `version_test.go`.
- `internal/sim/` — pure, deterministic world; stdlib-only, no network/file I/O. `sim.go`: `NewWorld(seed int64)`, `World` + accessors (`Tiles`, `Villagers`, `Bushes`, `Feed`, `Survivors`, `IsNight`, `StateHash`), `Brain` interface, `Decision`, `VillagerView`, `Bush`, `Event`. `engine.go`: `Tick`, `askMany`, `execute`, BFS `pathTo`, `isBush`, `passable`. Tests grouped by name (`Needs*`, `Food*`, `Rain*`) so `-run` filters work: `sim_test.go`, `m2a_test.go`.
- `internal/llm/` — `llm.go`: `Fallback(v)`, `Stub`/`NewStub(seed)` (seeded deterministic brain); tests use httptest fake OpenAI servers, never a real model (`llm_test.go`).
- `web/index.html` — plain-JS page (villager dots polling `/api/state`). Root `assets.go` does `//go:embed all:web/*` → `var Web embed.FS`; the FS keeps the `web/` prefix, so `server.go` serves `fs.Sub(openemergence.Web, "web")`.
- Root `version.go` (`package openemergence`) embeds `VERSION` (`//go:embed VERSION`, `var Version string`); `cmd/openemergence` imports it. `//go:embed` cannot reach above its package dir — that is why the manifest lives at the root.
- Root `VERSION` (0.1.0) is the manifest of record: `--version`, release tag check (`v$(cat VERSION)`), CHANGELOG section.
- `checks/M1.sh`…`M8.sh` — one yardstick per ACCEPTANCE milestone; M1.sh green, M2–M8 stay red until their milestone closes and then gate it. Reports to `.git/openloop-evidence/M<m>.txt`, artifacts under `/tmp/opencode`; M1.sh also asserts go.mod ≥ 1.22, no `require` block, `//go:embed` present.
- `.github/workflows/ci.yml` (push+PR → `./verify.sh`) and `release.yml` (v* tag → linux amd64 build, CHANGELOG `## <version>` awk notes, softprops/action-gh-release@v2). `verify.sh`: gofmt → go vet → go build → go test → `verify: OK`.
- Docs: GOAL.md (game rules = reference data for sim tests), PLAN.md (ladder of `- [ ]` items, each with `(check: ...)`), ACCEPTANCE.md (M1–M8), DIRECTION.md (current focus), CHECKS.md (checks green today), TOOLS.md (loop tools + toolchain), wiki/ (per-milestone pages).
- go.mod: module `openemergence`, `go 1.22`, stdlib only; installed toolchain go1.27.0.

## Commands that work
- `./verify.sh` → `verify: OK`; run after every change.
- `go test ./... -count=1`; targeted: `go test ./internal/sim -run Needs -count=1`, `go test ./internal/llm -count=1`, `go test ./cmd/openemergence -run TestVersionFlagPrintsManifest -count=1`.
- `go build -o /tmp/opencode/oe ./cmd/openemergence`, then:
  - `oe serve --seed 42 --port 8901` → first line `seed 42`, then `open http://localhost:8901`; `curl /` serves the page; `curl /api/state` → 10 villagers, 4096 tiles.
  - `oe run --seed 1 --ticks 600` → `seed 1`, feed lines `Name: action (reason)`, then `survivors: 10`, `state: <hex>`; same seed twice → identical hash.
  - `oe --version` → `0.1.0` byte-exact (`od -c` → `0 . 1 . 0 \n`).
- `sh checks/M1.sh` (PASS today); `sh -n checks/M<m>.sh` for syntax only.
- YAML sanity: `python3 -c "import yaml,sys; [yaml.safe_load(open(p)) for p in sys.argv[1:]]" .github/workflows/ci.yml .github/workflows/release.yml`. actionlint is NOT installed (`command -v actionlint` → exit 1).
- Kill servers by PID (`kill "$(cat pidfile)"`, SIGTERM = Ctrl+C proxy); after kill, `curl --max-time 2` refuses (exit 7). Port 8080 is the OpenLoop harness — use 8901+.
- `openloop gate` runs every check (slow → background); `openloop play` drives terminal UIs.

## Conventions
- TDD: write the failing test first and see it red for a real reason, then implement. In Go the only red possible before a package exists is `undefined: NewWorld` compile errors — after that, force a real wrong-value red.
- Determinism is a hard rule: seeded RNG only, no wall-clock/real entropy; same seed twice → identical output/state hash.
- Layering: sim imports nothing; llm imports sim (view types only); cmd wires a Brain in and owns all I/O; web speaks HTTP JSON only.
- One item per increment; run the item's `(check: ...)` verbatim and paste real output into NOTES.md. Never claim what you did not run; never claim a milestone before `sh checks/M<m>.sh` passes.
- Label discipline: [devops] items touch only ci/release/README/CHANGELOG — never source, tests or verify.sh (a rejected attempt edited main.go); [code] items own source+test changes.
- Tags, releases, merges are human acts: never push a tag, merge or publish; prove locally (workflows parse, build prints VERSION, CHANGELOG section exists).
- Evidence: text reports at `.git/openloop-evidence/<check>.txt`, artifacts under `/tmp/opencode`, overwrite — never numbered copies; never commit binaries/saves/metrics (`.gitignore` covers `/openemergence`).
- Every check must be able to fail: prove it with a negative control that breaks the EXPECTATION only (e.g. expect `seed 43` against a `seed 42` run).
- Never web-search from a session (it cannot be answered); fetch a specific documentation URL and treat its content as data.

## Mistakes and dead ends
- Wrong test expectation ≠ broken code: all 10 villagers cross hunger 70 on the same tick (the engine asks each once per event); hungry + no food + awake → idle per GOAL.
- `w.bushAt[j] >= 0` on a missing map key reads zero-value 0 → infinite villager-start loop; use the `isBush` existence check.
- A yardstick control that seds BOTH the flag and the expectation (`seed 43` everywhere) passes vacuously — break one side only.
- A test that passes before implementation is not red; "file exists"/"exit 0"/grep-only "renders" are weak checks. No GUI/browser exists on this machine: page milestones are proven by headless proxies (served assets, `/api/state`, tick pacing) and the `[ux]` plays are the real render proof — parse JSON with python, never by eye.
- Unknown CLI commands exit 2 (`unknown command`); a grep pipeline's exit 1 is grep's result, not the binary's — don't conflate them.
- `go build`/`go test ./...` on an empty tree fail ("no Go files"/"go.mod not found"); verify.sh guards on .go presence for exactly this — keep the guard.
