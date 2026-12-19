# ARCHITECTURE — OpenEmergence
One Go module `openemergence` (go.mod at root, stdlib-only server). This describes the shipped
0.1.0 tree as it stands: every module below exists, and the interfaces and HTTP contracts here were
checked against the code (internal/sim exports `NewWorld`/`Tick`/`Rain`/`StateHash`/`ReplaySave`/
`DayStats`/`TerrainCounts`/`Memories`/`Relation`/`Friends`/`Rivals`/`SetMemory`/`Brain`/`Decision`/`DayStat`/
`VillagerView`/`Memory` exactly
as listed).

## Modules (one job each)
- `cmd/openemergence` — CLI `serve|run|replay`: flags (`--llm-parallel`/`--llm-timeout` on serve and run, M5), save/metrics JSON I/O (metrics carry `sources:{model,stub,fallback}` — GOAL outcome 5), HTTP server serving embedded `web/`; `background.go` holds `asyncBrain` (serve's backgrounded asks).
- `internal/sim` — the world: map, villagers, needs, actions, tick loop, model events, state hash. Pure and deterministic; no network/file I/O.
- `internal/llm` — `Brain` implementations: seeded stub, OpenAI-compatible HTTP client (requests send `response_format {"type":"json_object"}`, GOAL.md L46; only `content` is parsed; `Parallel` bounds how many requests are open at once — M5's `--llm-parallel`), fallback rule, and `SourceMark` (the feed's source mark, M5b).
- `web/` — plain-JS page drawn with the vendored PixiJS v8 (`web/vendor/pixi.min.js` + MIT
  `LICENSE`, committed per GOAL.md's Constraint; PLAN.md's M1a ruling reinstates vendoring and
  retires goal 1's no-downloaded-library line). `web/app.js` builds a `PIXI.Application`, draws
  the 64×64 tile map with `PIXI.Graphics` and villager names with `PIXI.Text`; the hand-written
  canvas look-alikes are gone and the page carries no hand-made `<canvas>` (PixiJS creates it).
  Embedded into the binary via `embed`.
- root `version.go` (package `openemergence`) — embeds the root `VERSION` manifest for `--version`
  (added by the version-manifest increment: `//go:embed` cannot reach above a package directory, so
  the manifest lives at the root and `cmd/openemergence` imports it).

## Interfaces between them
```go
// internal/sim (no imports outside stdlib)
type World struct{ /* tiles, villagers, rng, tick, rain */ }
func NewWorld(seed int64) *World
func (w *World) Tick() []Event   // advance one tick; returned feed events
func (w *World) Rain()           // god action at current tick
func (w *World) StateHash() uint64 // world state + every memory + every relation score (GOAL L32/L52)
func ReplaySave(doc SaveDoc) ReplayResult // M6: rebuild from seed+decisions+god, per-tick hash diff (pure)
func (w *World) DayStats() []DayStat // per-game-day metrics rows (GOAL L16)
func (w *World) TerrainCounts() map[string]int // tile-kind counts for run --metrics (GOAL outcome 3, M3)
type Decision struct{ Action, Target, Say, Reason, Source string } // Source: stub/model/fallback (PLAN save contract decisions[].source, M4)
type Event struct{ Tick int; Villager, Action, Reason, Source string } // one feed line; Source (M5b) renders the feed's trailing mark via llm.SourceMark
type Memory struct{ Tick int; Kind, Text, Other string; BushX, BushY int } // M4a: one remembered event (GOAL.md "Memory"); Kind ∈ ate/met/talked/empty-bush/rain/received/berries-taken/death
type Relation struct{ Name string; Score, Reverse int } // M4b: one side of a pair's score (GOAL.md "Relationships"); Score is the holder's score of Name, Reverse the other side's
func (w *World) Relation(i, j int) int   // M4b: i's one-sided score of j, −100..100 from 0
func (w *World) Friends(i int) []Relation // M4b: villagers i scores ≥30 (with Reverse)
func (w *World) Rivals(i int) []Relation  // M4b: villagers i scores ≤−30 (with Reverse)
type DayStat struct{ Day, Population, Food int; Actions map[string]int } // metrics row per game day
type Brain interface{ Decide(v VillagerView) (Decision, error) } // sim calls only at events
type AsyncBrain interface { Brain; Arrivals() []Arrival; Waiting(name string) bool } // M5: background asks — Decide returns pending (empty Decision), landed replies queue for the next tick to apply at the tick they arrive (GOAL "Model requests")
type Arrival struct { Name string; Decision Decision } // one landed reply
func (w *World) SourceCounts() map[string]int // M5: recorded decisions by source (model/stub/fallback — GOAL outcome 5's metrics)
// VillagerView.Memories (M4a) carries the 8 newest memories plus every
// memory about the villagers next to it; World.Memories(i) lists one
// villager's memories newest first (≤20, oldest dropped first).
// VillagerView.AdjacentRelations (M4b) carries the scores of the villagers
// next to it (GOAL.md "Relationships": the model gets the scores of the
// villagers next to it).
// cmd wires a Brain into sim; llm imports sim only for VillagerView; sim imports neither.
// M4c (GOAL.md "Relationships"/"Memory"): `give` joins ActionNames (nine
// actions; the metrics day rows carry `give` too) — it hands 1 carried item
// to an adjacent villager and calls noteFoodReceived (receiver +15, "received"
// memory). World.SetMemory(false) (run --no-memory) makes remember() a no-op;
// relationship scores still apply. VillagerView carries AdjacentFriendHunger
// (an adjacent villager i scores ≥30, -1 when none — the stub gives when it
// is >70 and the stub carries ≥3), EmptyBushes (tiles of bushes i found
// empty within EmptyBushSkipTicks=36 ticks) and AdjacentEmptyBush (an
// adjacent empty bush not in that window — the stub tries it; the engine's
// refusal feeds say "bush empty"/"no bush", the outcome-4 comparison counts
// them). M4 (foraging robustness, outcome 4 "all 10 alive"): a hungry
// villager standing on a ripe field tile harvests it before seeking a
// distant bush, and an awake villager beside a bush holding berries stocks
// its carry up to StockCap=5 while not hungry, so hunger 70 usually finds
// food in hand; seed 1 @10000 ends 10/10. Every Brain marks its decisions
// Source ("stub"/"model"/"fallback") and the save's decisions carry it.
```

`GET /api/state` JSON (cmd): `{seed, tick, day, time, rain, tiles[4096], bushes[{x,y,berries}], field[{x,y,ripe}], villagers[{id, name, x, y, hunger, energy, health, carry, action, last}], feed[]}` — `bushes` added by M3b so the page can draw berry bushes on the map (sim already exposed `Bushes()`; GOAL.md L6/L25). M5a added `field` (the 16 farm field tiles with ripeness, GOAL.md L25 — the page's existing `s.field` branch could never fire before; sim's field + `World.Rain()`/`IsRaining()` back it, GOAL.md L9) and made `rain` real (`stateOf` sets it from `IsRaining()`; `POST /api/rain` fires the god action under the world mutex). M4a reshaped two entries: `feed[]` is now strings `Name: action (reason)` (GOAL.md L7's "Mira: gather berries (hungry)" lines, the same shape the headless `run` prints — the item check requires `(`/`)` inside every entry, which object entries cannot satisfy), and `last[]` is populated from the sim's new per-villager `Recent(i)` history (`{tick, action, target, say, reason}`, capped at 10, GOAL.md L8) instead of being always empty. M4a added, per villager, `memories[]` — `{tick, kind, text}` newest-first, ≤20, oldest dropped first (GOAL.md L9's "memories (newest first)" and the PLAN contract) — recorded by the engine at meals, meetings, speech, empty-bush finds (with the tile), rain starting, food received (the give action wires it in M4c), last berries taken from a bush walked to and witnessed deaths; the selected villager's panel (`renderSel`) shows them and the model's user message lists them (llm). M4b added, per villager, `relations[]` — `{name, score, kind}` where kind is `friend` (score ≥30) or `rival` (score ≤−30) (GOAL.md L9's "friends and rivals with their scores" and the PLAN contract; sim's `Friends`/`Rivals` behind it) — and the model's user message lists the scores of the adjacent villagers (`VillagerView.AdjacentRelations`, GOAL.md "Relationships"). M4 landed the save-contract keys `checks/M4.sh` asserts: the save document now covers `memories`, `relations` and `decisions[].source` (below); `StateHash` coverage of memories/relations and the replay/`--load` continuity stay M6's yardstick work. M5b (GOAL.md L10) added, per villager, `thinking` — true while a model reply is in flight, from cmd's `askTracker`/`trackedBrain` wrapping the HTTP brain in `serve` (the panel's `renderSel` says `thinking…` for it) — and every `feed[]` entry now ends with its source mark `(model)`/`(stub)`/`(fallback: timeout)` (`llm.SourceMark` over the sim `Event.Source` that `askMany` records). Requests send `response_format {"type":"json_object"}` (GOAL.md L46's measured Qwen-35B behaviour; the fields live in the system message), only `content` is parsed, and a prose reply triggers the fallback. M5 closed the live gap: `serve` wraps the HTTP brain in cmd's `asyncBrain` (`background.go`) — asks run in goroutines bounded by the llm client's `--llm-parallel` gate, `--llm-timeout` (default 30s) decides when a reply counts as failed, landed replies apply at the tick they arrive (sim `AsyncBrain`), the clock keeps its 2 ticks/s while a model thinks and `/api/state` is reachable mid-request (`thinking…` is live, GOAL outcome 5); headless `run` still waits for each reply (GOAL.md L12).

`POST /api/pause`, `POST /api/play`, `POST /api/speed` (1|4|16) — M3's page controls (PLAN contract): `paceCtrl` in cmd carries them to `stepWorldPaced`, which paces the world at 500ms/speed and holds it still while paused (GOAL.md L7/L23).

`POST /api/save` → `{"path": ...}` (M5b, GOAL.md L10): cmd's `save.go` writes `w.Snapshot()` — the sim's save document `{seed, tick, rng, tiles, bushes, field, villagers, memories[{villager, tick, kind, text, other, bushX, bushY}], relations[{villager, name, score}], decisions[{tick, villager, action, target, say, reason, source}], god[{tick, action}], rainUntil, hashes[uint64]}` (PLAN contract; GOAL.md L32: every decision and god action with its tick, so a replay never needs the model; `memories`/`relations`/`decisions[].source` added by M4 — the save-contract keys `checks/M4.sh` asserts, `LoadSave` restores them so a loaded world keeps its scores and memories; `hashes` added by M6 — the StateHash after each tick mixed with a digest of the decisions recorded that tick (the hash covers the decision log, so a tampered decision differs even when every decision is idle; StateHash itself covers memories and relation scores per GOAL L52), so a replay can report the exact first differing tick, GOAL.md L12) — under the world mutex and answers the absolute path. The path is `serve --load FILE`'s file when there is one (the round trip stays one file), else `world-save.json` in the server's cwd (gitignored). `sim.SaveDoc`/`Snapshot`/`LoadSave` keep sim pure — cmd does the file I/O; the engine records every decision in `askMany`, every `Rain()` in `godLog`, and every tick's state hash at the end of `Tick`. `serve --load FILE` continues that world where it stopped (seed/tick/needs/paths/rain restored; the stub brain restarts from the world seed); `run --save FILE` writes the save after the state line. The page's Save button posts `/api/save` and shows the path in `#saved` (GOAL.md L10).

`openemergence replay FILE` (M6, GOAL.md L12/L18): cmd reads the save and calls the pure `sim.ReplaySave` — rebuilds from the seed, fires each recorded rain god when the replayed world stands on its tick, feeds each tick's recorded decisions to the engine in order (a replay brain; the model is never called), compares the replayed StateHash mixed with the digest of that tick's recorded decisions against the save's `hashes` tick by tick, and finally against the save's own world. Output: `state: <hex>` — the save's last per-tick hash (world state + that tick's decision digest) — + `replay ok` (exit 0) or `tick N differs` (exit 1, N = first differing tick).

## Dependencies
cmd → sim, llm, web(embed). llm → sim (view types only). sim → nothing. web → nothing (speaks HTTP JSON to cmd). Core logic never depends on the frontend.

## Tests, checks, reference data
Unit tests beside code (`*_test.go`); `internal/llm` tests use an httptest fake OpenAI server, never a real model; sim tests assert GOAL.md's numbers (144 ticks/day, needs, bush regrow, ripen times) — GOAL.md is the reference data, no external vectors. Headless checks: `run --metrics` + `replay` (outcome 2/4); `./verify.sh` gates gofmt/vet/build/test. CI + release workflows in `.github/workflows/`; `Dockerfile`, `README.md`, `CHANGELOG.md` at root; saves/metrics never committed.
