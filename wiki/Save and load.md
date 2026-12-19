# Save and load

M5b: the Save button, `POST /api/save`, `serve --load FILE`, `run --save FILE`.

## The save document
- **verified (spec)**: PLAN contract + GOAL.md L32 — `{seed, tick, rng, tiles, bushes, field, villagers, decisions[{tick, villager, ...}], god[{tick, action}]}`; a save holds every decision and every god action with its tick, so a replay never needs the model. `sim.SaveDoc` (internal/sim/save.go) carries those keys plus `rainUntil` and per-villager `path`/`recent` so a loaded world continues exactly. `rng` records the seed the world RNG was built from — math/rand is deterministic from its seed and the engine never draws from it after world creation, so the seed is the state.
- **verified (our build)**: `askMany` (engine.go) appends every decision; `Rain()` appends `{tick, "rain"}` to `godLog`; `Snapshot`/`LoadSave` round-trip the state hash, needs, positions, bushes, field and rain (TestSaveRoundTripRestoresWorld; cmd TestM5bLoadContinuesSavedWorld: loaded hash == saved hash, tick 50 → 51 continues).
- **verified (our build)**: `POST /api/save` answers `{"path": ...}` under the world mutex and writes the file (TestM5bSaveEndpoint reads the raw file back as contract JSON). The path is the `--load` file when serve loaded one (round trip stays one file), else `world-save.json` in the server's cwd (gitignored). `run --save`'s loaded hash equals the run's `state:` line (TestM5bRunSaveFlag).

## Page
- **verified (spec)**: GOAL.md L10 — Save writes the world to a file and shows the file's path in the panel.
- **verified (our build)**: `#save` button POSTs `/api/save`; `#saved` shows `saved: <path>` — driven headlessly via oe-mapshot `--click save --reply /api/save '{"path":...}'` (TestM5bPageSaveHeadless; `--reply` is the generic canned-POST-reply driver arg added to oe-mapshot in this increment).

## Replay (M6)
- **verified (spec)**: GOAL.md L12/L18/L32 — `replay SAVE` re-applies the save's recorded decisions and god actions from the seed (never the model) and prints the final state hash + `replay ok`, or the first tick where the state differs.
- **verified (our build)**: `sim.ReplaySave` (internal/sim/replay.go) rebuilds from `doc.Seed`, fires each recorded rain god when the replayed world stands on its tick (Rain() records the tick it fired on), feeds each tick's decisions to the engine in recorded order, and compares the replayed StateHash against the save's new `hashes` (StateHash after each tick, appended in `Tick()`) — the exact first differing tick. cmd `replay FILE` prints `state: <hex>` + `replay ok` exit 0, `tick N differs` exit 1. Evidence: `sh checks/M6.sh` → PASS (replay hash == run hash d637285ec6d5d056; tampered decision → `tick N differs`; state tamper → `tick 600 differs`); `go test ./internal/sim -run M6` + `./cmd/openemergence -run M6` → ok (rain alignment: planted crop ripens in the rain exactly).
- **our build, noted**: replay cannot reproduce states reached by direct field manipulation (not in decisions) — saves are worlds of decisions + seed only.
- **our build, noted**: after `serve --load`, the stub brain restarts from the world seed (the save holds decisions up to the save point only); `serve --load` + `--seed` together uses the save (seed flag ignored) — GOAL.md names no precedence, the save is the world of record.