# Save and load

M5b: the Save button, `POST /api/save`, `serve --load FILE`, `run --save FILE`.

## The save document
- **verified (spec)**: PLAN contract + GOAL.md L32 — `{seed, tick, rng, tiles, bushes, field, villagers, decisions[{tick, villager, ...}], god[{tick, action}]}`; a save holds every decision and every god action with its tick, so a replay never needs the model. `sim.SaveDoc` (internal/sim/save.go) carries those keys plus `rainUntil` and per-villager `path`/`recent` so a loaded world continues exactly. `rng` records the seed the world RNG was built from — math/rand is deterministic from its seed and the engine never draws from it after world creation, so the seed is the state.
- **verified (our build)**: `askMany` (engine.go) appends every decision; `Rain()` appends `{tick, "rain"}` to `godLog`; `Snapshot`/`LoadSave` round-trip the state hash, needs, positions, bushes, field and rain (TestSaveRoundTripRestoresWorld; cmd TestM5bLoadContinuesSavedWorld: loaded hash == saved hash, tick 50 → 51 continues).
- **verified (our build)**: `POST /api/save` answers `{"path": ...}` under the world mutex and writes the file (TestM5bSaveEndpoint reads the raw file back as contract JSON). The path is the `--load` file when serve loaded one (round trip stays one file), else `world-save.json` in the server's cwd (gitignored). `run --save`'s loaded hash equals the run's `state:` line (TestM5bRunSaveFlag).

## Page
- **verified (spec)**: GOAL.md L10 — Save writes the world to a file and shows the file's path in the panel.
- **verified (our build)**: `#save` button POSTs `/api/save`; `#saved` shows `saved: <path>` — driven headlessly via oe-mapshot `--click save --reply /api/save '{"path":...}'` (TestM5bPageSaveHeadless; `--reply` is the generic canned-POST-reply driver arg added to oe-mapshot in this increment).

## Open ends
- **theory/next (M6)**: `replay SAVE` re-applies the recorded decisions from the seed and prints the state hash + `replay ok` — the document already holds everything needed; M6 adds the replayer and the diff report. checks/M5.sh's save/--load section passes with this increment; its outcome-3 (rain harvests > dry) still waits on the stub's plant/harvest.
- **our build, noted**: after `serve --load`, the stub brain restarts from the world seed (the save holds decisions up to the save point only); `serve --load` + `--seed` together uses the save (seed flag ignored) — GOAL.md names no precedence, the save is the world of record.