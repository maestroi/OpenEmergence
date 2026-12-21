# ARCHITECTURE — OpenEmergence
One Go module `openemergence` (go.mod at root, stdlib-only server). This describes the shipped
0.2.0 tree as it stands: every module below exists, and the interfaces and HTTP contracts here were
checked against the code (internal/sim exports `NewWorld`/`Tick`/`Rain`/`StateHash`/`ReplaySave`/
`DayStats`/`TerrainCounts`/`Memories`/`Relation`/`Friends`/`Rivals`/`SetMemory`/`Brain`/`Plan`/`PlanStep`/
`Planner`/`Classes`/`AskCounts`/`Decision`/`DayStat`/`VillagerView`/`Memory` exactly
as listed).

## Modules (one job each)
- `cmd/openemergence` — CLI `serve|run|replay`: flags (`--llm-parallel`/`--llm-timeout` on serve and run, M5; M3b `--llm-think off|on` default off and `--llm-max-tokens N` default 300/600; T1 `--villagers N` default 20 (the goal-4 stock world; the knob stays the load-test knob) and `--resource-scale F` default 1 on serve and run, the load-test knobs; M7a `--autosave DIR` on serve — default `autosave/` next to the start dir, the whole world (sim.Snapshot) written at 06:00 every game day, newest 7 kept; M7: each autosave holds the decisions since the previous autosave (`baseTick` window) and trims the world log it wrote (`sim.TrimLogs`), keeping documents under 1 MB however long the village ran — and `--resume DIR`, continuing from the newest autosave via the same Snapshot/LoadSave path as `--load`; `autosave.go` holds `autosaver.afterTick` under the world mutex, `newestAutosave`/`pruneAutosaves`), save/metrics JSON I/O (metrics carry `sources:{model,stub,fallback}` — GOAL outcome 5 — and from M1a `classes:{plan_step,routine,decision,fallback}` and `asks:{decision,plan,total,per_day}` — GOAL outcomes 1/2), HTTP server serving embedded `web/`; `background.go` holds `asyncBrain` (serve's backgrounded asks, M2a: day-plan asks run in the background too — `Plan` returns `sim.ErrPlanPending` and the landed plan or failure queues in `PlanArrivals`; a villager with any ask in flight is not asked again — one request per villager at a time); `asktrack.go` carries the model panel's live numbers (mode model/stub; M4a: `llm.Reporter` callbacks from `HTTPClient` count requests open at the model separately from requests waiting for a free slot, and measure average reply time from send to reply; `thinking` still spans the villager's whole ask). `background.go` attaches the tracker as the HTTP client's reporter.
- `internal/sim` — the world: map, villagers, needs, actions, tick loop, day plans (M1a), routine actions without the model (M1b-1, GOAL "Routine": eat above hunger 70 with food carried; sleep 22:00–06:00 or below energy 15; 06:00 wakes; routines never touch the plan, record no decision and are marked `(routine)` in the feed and the `routine` class), model events, state hash. Pure and deterministic; no network/file I/O. Goal-4 M1a: the stock world is a village world — 20 villagers (GOAL "How a person uses it"), one finished storehouse beside the field holding 20 food + 10 wood and no houses (`Village` stock + `Building` list behind `VillageStock()`/`Buildings()`; `placeStorehouse` carves the block deterministically from the terrain), villagers with job `none` (`Villager.Job`); the village rides the save (`village`/`buildings`/`villagers[].job`) and the state hash (GOAL "Conventions"). Goal-4 M1b: the village work — chop/quarry/fish/deposit/take (ActionNames now fourteen), rock outcrops on the terrain (a grass overlay, 2-4 of 6-20 tiles from their own seeded stream), the carry cap spanning food/wood/stone/fish, the storehouse capacity (100 per storehouse) and routine eating from an adjacent storehouse (GOAL "Wood"/"Stone"/"Fish"/"Storehouse"); the rocks, stumps and work-in-flight ride the save and the state hash too. Goal-4 M1d: births — the day-turn rule (a couple each scoring the other ≥50 sharing a house with a free bed — a couple shares one bed — while the storehouse holds ≥2 food per villager, at most once every 3 game days per house, population cap 60) produces a child with a seed name and personality that eats and sleeps, never works (job `none`) and becomes an adult after 4 game days; `World.Births()` and `DayStat.Births` report them, and the child, the cooldown and the count ride the save and the state hash (GOAL "Families and births", pinned by `TestBirths`). Goal-4 M1d-pre (GOAL "Jobs"): the job channel — a decision names the job it works by (`Decision.Job`), the engine routes a valid name onto `Villager.Job` (a child never works and an unknown name is refused — `validJob`), the named job rides the recorded decision (`decisions[].job`), the save and the decision digest, `VillagerView.Job` carries it to the brain, and the stub names jobs by the storehouse's need (`jobForNeed`: scarce under 2 food/villager → fisher/farmer, plentiful over 5 → hauler/woodcutter/builder, the middle keeps the job, split by a stable per-name hash so the same hands work every day) — pinned by `TestJobsByNeed` (the run-level economy leg stays red: the berry regrow cap is 80 food/day against ≈96/day demand at pop 20 — NOTES.md). M2a: `PlanArrival`/`ErrPlanPending` (backgrounded plan asks), `ModelShares()` (last game day's model/routine/fallback decision shares for the panel). M4b (goal-3): a brain implementing `ModelBacked() bool` makes its villagers model-first — when their day plan is unusable or a finished model plan is cleared, the villager holds no plan and the engine asks the model for the next decision (before the routine layer, 6-tick spaced, async-in-flight not re-asked; an `idle` reply never wakes a sleeper) instead of letting routine rules fill the day; a replay consumes a recorded model-first decision at its recorded tick (`rec` path, no ask slot). The stub is not model-backed, so its ask budget and seed-1 metrics are unchanged.
- `internal/llm` — `Brain` implementations: seeded stub, OpenAI-compatible HTTP client (`Reporter`/`SetReporter` deliver the panel's live gate and reply counts, M4a; requests send `response_format {"type":"json_object"}`, GOAL.md L46, and `max_tokens` 300 for a decision / 600 for a day plan (M3b: `--llm-max-tokens N` overrides the decision limit, plan 2N) plus M3b `chat_template_kwargs {"enable_thinking": false}` unless `--llm-think on`; an HTTP 503 increments `NoSlotCount()` and returns `ErrNoFreeSlot` (no free slot for auto speed, the fallback reason says `no free slot`, not a failed model); M6b adds `TakeWindow()` — the auto tuner's view of one window of requests (longest slot wait, live waiting/open counts, the gate's slot count, the 503 count), resetting the window counters (GOAL.md L40, `TestAutoTune`); only `content` is parsed; `Parallel` bounds how many requests are open at once — M5's `--llm-parallel`; from M2a a decision ask takes the next free slot before queued day-plan asks (so morning plans cannot starve decisions against a slow server, checks/M5.sh); M2: `HTTPClient.Plan` asks for the day plan and parses `{"goal","steps":[{action,target,why}]}` with 3-6 allowed actions, accepting a target as a string, `[31,18]` or `{"x":31,"y":18}` normalised to `"x,y"`; an invalid plan errors so the engine asks a decision instead), fallback rule, `SourceMark` (the feed's source mark, M5b; `(routine)` from M1b-1), and `Stub.Plan` (M1a: decide()'s priorities as a day plan — a goal and 3-6 steps).
- `web/` — plain-JS page drawn with the vendored PixiJS v8 (`web/vendor/pixi.min.js` + MIT
  `LICENSE`, committed per GOAL.md's Constraint; PLAN.md's M1a ruling reinstates vendoring and
  retires goal 1's no-downloaded-library line). `web/app.js` builds a `PIXI.Application`, draws
  the 64×64 tile map with `PIXI.Graphics` and villager names with `PIXI.Text`; the hand-written
  canvas look-alikes are gone and the page carries no hand-made `<canvas>` (PixiJS creates it).
  `layoutNames` (M8a, GOAL "Villager names never draw on top of each other") resolves the name
  layout every frame — a name that would overlap an already-placed one moves up until clear — and
  records the laid-out boxes on `window.__nameBoxes` (`{x,y,w,h}` CSS px, viewport coords, the PLAN
  contract the overlap check reads). Embedded into the binary via `embed`.
- root `version.go` (package `openemergence`) — embeds the root `VERSION` manifest for `--version`
  (added by the version-manifest increment: `//go:embed` cannot reach above a package directory, so
  the manifest lives at the root and `cmd/openemergence` imports it).

## Interfaces between them
```go
// internal/sim (no imports outside stdlib)
type World struct{ /* tiles, villagers, rng, tick, rain, village stock, buildings */ }
func NewWorld(seed int64) *World // the stock village world: 20 villagers, one finished storehouse beside the field (20 food + 10 wood), no houses, jobs "none" (GOAL-4 "How a person uses it")
func NewWorldScaled(seed int64, villagers int, resourceScale float64) *World // T1 load-test knobs: population and every resource source (bush count xF^2 — measured: contention binds under load, not total supply; bush capacity xF; regrowth 36/F; field tiles ceil(sqrt(16F)); defaults 20/1 are the stock world, hash unchanged); every world gets the stock storehouse
type Village struct{ Food, Wood, Stone, Fish int } // goal-4: the storehouse stock (GOAL "Storehouse")
type Building struct{ Kind string; X, Y int; Done bool; WoodNeed, StoneNeed, Work int } // goal-4: a village building (GOAL "Buildings"); M1c construction — an open site's remaining materials (WoodNeed/StoneNeed) and banked work (Work)
func (w *World) VillageStock() Village
func (w *World) Buildings() []Building
func NewSupplyLedger(villagers int, f float64) SupplyLedger // T1 M6-speed load test: one game day of every resource source (berries 80·F^3, field ceil(sqrt(16F)) food) against demand (villagers·144/30 food); counts derived from a real NewWorldScaled
func (w *World) Tick() []Event   // advance one tick; returned feed events
func (w *World) Rain()           // god action at current tick
func (w *World) StateHash() uint64 // world state + every memory + every relation score (GOAL L32/L52)
func ReplaySave(doc SaveDoc) ReplayResult // M6: rebuild from seed+decisions+god, per-tick hash diff; M7: a windowed save (baseTick > 0) verifies the recorded world against the last recorded hash instead of rebuilding, and re-pins every window tick's digest when the document carries `states` (pure)
func (w *World) DayStats() []DayStat // per-game-day metrics rows (GOAL L16)
func (w *World) TerrainCounts() map[string]int // tile-kind counts for run --metrics (GOAL outcome 3, M3)
type Decision struct{ Action, Target, Say, Reason, Source, Job string } // Source: stub/model/fallback (PLAN save contract decisions[].source, M4); Job: the job the decision works by — goal-4 M1d-pre (GOAL "Jobs"), the engine routes a valid name onto Villager.Job ("" leaves it unchanged)
type Event struct{ Tick int; Villager, Action, Reason, Source string } // one feed line; Source (M5b; "routine" from M1b-1) renders the feed's trailing mark via llm.SourceMark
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
type PlanStep struct{ Action, Target, Why string } // M1a: one step of a day plan (GOAL "Day plan reply": action/target/why)
type Plan struct { Goal string; Steps []PlanStep; Source string } // M1a: a day plan — a goal and 3-6 steps (GOAL "Day plan")
type Planner interface { Brain; Plan(v VillagerView) (Plan, error) } // M1a: a Brain that answers day plans; non-Planners keep goal 2's single-decision path
func (w *World) Plan(i int) (Plan, int) // M1a: villager i's plan + the index of the step being run (-1 when none)
func (w *World) Classes() map[string]int // M1a: run totals of plan_step/routine/decision/fallback (GOAL outcome 2)
func (w *World) AskCounts() map[string]int // M1a: ask totals decision/plan (GOAL outcome 1)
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
// Goal-4 M1b (GOAL "Wood"/"Stone"/"Fish"/"Storehouse"): `chop`, `quarry`,
// `fish`, `deposit` and `take` join ActionNames (fourteen actions; the
// metrics day rows carry them too, zeroed until a stub or model acts). A
// tree takes 4 chops (ChopWork) for 2 wood and leaves a stump that regrows
// after 2 game days (StumpRegrowDays); a rock tile holds 10 stone
// (RockStonePerTile) and 6 quarry ticks (QuarryWork) drain 1 stone, the tile
// back to grass; from a tile next to water 6 fish ticks (FishWork) give 1
// fish, 4 within 5 tiles of a finished fishing hut (FishWorkHut, M1c builds
// none yet). Rocks are an overlay on grass (`World.rockAt` tile→stone,
// `generateRocks` places 2-4 outcrops of 6-20 tiles from their own seeded
// stream — the landscape rng never moves, so the pre-M1b worlds and their
// goldens stay); stumps likewise (`World.stumpAt` tile→regrow tick). The
// carry cap (CarryCap=10) spans food, wood, stone and fish together
// (`Villager.CarryWood/CarryStone/CarryFish`, `carryTotal()`); `deposit`
// hands every carried kind to an adjacent storehouse and is refused when it
// would exceed the village capacity (StorehouseCap=100 per storehouse),
// `take` takes up to 10 food back; routine eating takes storehouse food when
// the villager is next to one and carries none (no decision, `(routine)`).
// VillagerView carries the work view: CarryWood/CarryStone/CarryFish,
// AdjacentTree/AdjacentRock/NearWater/AdjacentStorehouse and NearestWaterX/Y,
// NearestTreeX/Y, NearestStorehouseX/Y (-1,-1 when none is reachable); the
// stub's decide fishes the water an adjacent tile holds when a fed villager
// with room in hand is asked off the field (the hunger rules keep the
// survival foraging, so M4's all-survive and M5's field goldens never move;
// a villager asked on a ripe tile harvests it whatever its hunger — the day
// plan's ripe-tile step does the same), deposits beside the storehouse
// carrying, and the day plan walks to the storehouse to deliver.
//
// Goal-4 M1c (GOAL "Buildings"): `propose`, `deliver` and `build` join
// ActionNames (seventeen actions; the metrics day rows carry them too).
// `propose` opens a construction site for a building kind on a tile (target
// "kind,x,y") under the placement rules — clear grass, not touching
// water/trees/rock/buildings, the nearest tile ≤12 from a storehouse
// (BuildStorehouseRange), at most two open sites (SiteCap) — or is refused
// with its reason (`World.proposeReason`); the stock must cover the kind's
// cost (a house 10 wood / 4 stone / 12 work — `BuildingSpec`/`buildingSpecs`,
// footprint `BuildingSpan`). `deliver` hands what a carrier stands beside a
// site into its WoodNeed/StoneNeed, `build` banks 1 work a tick once the
// materials are all there; the finishing build carries the feed line
// "<kind> finished" (the transient `World.finishKind`, one event one counted
// action — the parity the metrics feed/action counts keep). A house's beds go
// to the sleep-outside villagers first by ID (`assignBeds`, HouseBeds=4, a bed
// restores BedEnergyPerTick=4 energy a tick instead of OutsideEnergyPerTick=3);
// a farm plot adds its 8 field tiles (`addPlotTiles`). The site's needs, who
// sleeps outside and the building the village most needs ride VillagerView
// (OpenSites, SiteAdjacent/SiteReady/SiteNeedWood/SiteNeedStone/SiteX/SiteY,
// SleepingOutside, BuildKind/BuildX/BuildY, VillageFood/Wood/Stone, Day,
// Villagers); `take` is haul-first (an open site's materials reach the carrier
// before food). A dead villager's carried materials go back to the storehouse,
// so a site is never stranded by its hauler's death. The site's needs/work and
// each villager's home ride the save and the state hash. The stub stocks the
// first house's stone only from a village with hands to spare (Villagers≥15 —
// M4's 10-villager world keeps every hand foraging and its give golden intact).
```

**Day plans (M1a, GOAL "Day plan").** The engine holds each villager's plan:
`askMany` runs the plan's current step — one recorded decision, one ask slot —
instead of asking for a fresh decision; a refused step is skipped and noted in
the feed (`Name: skipped <action> (refused by the engine)`), and the chain ends
on a refusal, as in goal 2. A finished plan is cleared and the ask ends there:
a replay hands the recorded decisions to the engine one ask at a time, so a
finished plan that chained into a new one inside the same ask would record more
decisions than the replay consumes (seen as `tick N differs`; M6 replay parity
pins it). A villager with no plan asks a `Planner`; the plan ask is free (no
recorded decision, no slot), and an invalid plan (not 3-6 steps of allowed
actions, GOAL "Day plan reply") triggers a decision instead. Re-plan clears
keep a plan from carrying a villager past its own need: 06:00/22:00, spawn,
hunger/energy crossings, a walk's arrival, a new adjacency (both villagers),
and a need that outlives its action. Night plans are sleeps, so evening
meetings leave sleepers asleep until the 06:00 re-plan. `Stub.Plan` mirrors
`decide()`'s priorities (eat/sleep first, gather when food is low, farm when
the field is ready, visit a friend) padded with local steps, patrol last.
Metrics gain `classes:{plan_step,routine,decision,fallback}` (all four keys
always present) and `asks:{decision,plan,total,per_day}` (`per_day` = total /
game days); the feed's plan asks render `Name plans: <goal> (mark)`.

`GET /api/state` JSON (cmd): `{seed, tick, day, time, rain, tiles[4096], bushes[{x,y,berries}], field[{x,y,ripe}], villagers[{id, name, x, y, hunger, energy, health, carry, action, last}], feed[]}` — `bushes` added by M3b so the page can draw berry bushes on the map (sim already exposed `Bushes()`; GOAL.md L6/L25). M5a added `field` (the 16 farm field tiles with ripeness, GOAL.md L25 — the page's existing `s.field` branch could never fire before; sim's field + `World.Rain()`/`IsRaining()` back it, GOAL.md L9) and made `rain` real (`stateOf` sets it from `IsRaining()`; `POST /api/rain` fires the god action under the world mutex). M4a reshaped two entries: `feed[]` is now strings `Name: action (reason)` (GOAL.md L7's "Mira: gather berries (hungry)" lines, the same shape the headless `run` prints — the item check requires `(`/`)` inside every entry, which object entries cannot satisfy), and `last[]` is populated from the sim's new per-villager `Recent(i)` history (`{tick, action, target, say, reason}`, capped at 10, GOAL.md L8) instead of being always empty. M4a added, per villager, `memories[]` — `{tick, kind, text}` newest-first, ≤20, oldest dropped first (GOAL.md L9's "memories (newest first)" and the PLAN contract) — recorded by the engine at meals, meetings, speech, empty-bush finds (with the tile), rain starting, food received (the give action wires it in M4c), last berries taken from a bush walked to and witnessed deaths; the selected villager's panel (`renderSel`) shows them and the model's user message lists them (llm). M4b added, per villager, `relations[]` — `{name, score, kind}` where kind is `friend` (score ≥30) or `rival` (score ≤−30) (GOAL.md L9's "friends and rivals with their scores" and the PLAN contract; sim's `Friends`/`Rivals` behind it) — and the model's user message lists the scores of the adjacent villagers (`VillagerView.AdjacentRelations`, GOAL.md "Relationships"). M4 landed the save-contract keys `checks/M4.sh` asserts: the save document now covers `memories`, `relations` and `decisions[].source` (below); `StateHash` coverage of memories/relations and the replay/`--load` continuity stay M6's yardstick work. M5b (GOAL.md L10) added, per villager, `thinking` — true while a model reply is in flight, from cmd's `askTracker`/`trackedBrain` wrapping the HTTP brain in `serve` (the panel's `renderSel` says `thinking…` for it) — and every `feed[]` entry now ends with its source mark `(model)`/`(stub)`/`(fallback: timeout)` (`llm.SourceMark` over the sim `Event.Source` that `askMany` records). Requests send `response_format {"type":"json_object"}` (GOAL.md L46's measured Qwen-35B behaviour; the fields live in the system message), only `content` is parsed, and a prose reply triggers the fallback. M5 closed the live gap: `serve` wraps the HTTP brain in cmd's `asyncBrain` (`background.go`) — asks run in goroutines bounded by the llm client's `--llm-parallel` gate, `--llm-timeout` (default 10s from M4c — the gate queue caps at 10 one-per-villager asks, so a 30s deadline could never fire against the 5s fake and GOAL outcome 5's fallback rise was unreachable) decides when a reply counts as failed, landed replies apply at the tick they arrive (sim `AsyncBrain`), the clock keeps its 2 ticks/s while a model thinks and `/api/state` is reachable mid-request (`thinking…` is live, GOAL outcome 5); headless `run` still waits for each reply (GOAL.md L12). Goal-4 M1a added top-level `village:{food,wood,stone,fish,population,births,deaths,sleeping_outside,sites:[{kind,x,y,progress,need}]}` (the storehouse stock, the population with births and deaths so far, everyone sleeping outside until houses land, no open sites until M1c) and `buildings:[{kind,x,y,done}]`, and per villager `job` (string, `"none"` until a job is named), `is_child` (bool, false until M1d), `home` (building index or null, null until M1c) and `family` (names, empty until M5) — the village panel's data; the panel itself is M3. Goal-4 M1c fills the construction half: `village.sites[]` now carries the open sites (`progress` = banked work ×100 / the kind's work, 0 until the materials are there; `need` = "wood W, stone S" still owed) and a finished house's `home` is the bed's building index; the metrics day rows gained `buildings:{house,storehouse,fishing_hut,farm_plot,open_sites}`. Goal-4 M1d fills the births half: `village.births` is the real count of children born so far and per-villager `is_child` is the child flag; the metrics day rows gained `births` (children born in the game day); the feed prints the birth line `Ana and Oskar have a child: Lio` (source-marked like every other line); the save carries `villagers[].isChild`/`bornTick` and the per-house birth cooldown (`birthCooldown` — the once-every-3-game-days rule), and the state hash covers the child and the cooldown (GOAL "Conventions"). Bed reading (GOAL fixes no bed granularity): a house sleeps 4 beds and a finished house hands all of them out (M1c), so a couple scoring each other ≥50 shares one bed — the only reading under which "sharing a house with a free bed" can ever hold; children sleep outside (M5 gives house beds to sleep-outside villagers). M6a (GOAL.md L6) added top-level `pace:{mode, day_seconds, text}` — `mode` is `"auto"` while the game chooses the day length (`serve --day auto`, rung 1: the stub runs at `--day-min`, 72 s), else `"fixed"` (the `--day D` length, default 72 s); `day_seconds` is the current 1× day length and `text` the rendered panel line (`1 day = 4 min (auto)`); the page's `#pace` shows it and the speed selector gained an **auto** choice beside 1×/4×/16×.

`POST /api/pause`, `POST /api/play`, `POST /api/speed` (1|4|16|auto — M6a adds `auto`, which switches `paceCtrl` to the auto day length) — M3's page controls (PLAN contract): `paceCtrl` in cmd carries them to `stepWorldPaced`, which paces the world at (day length / 144)/speed — 500 ms at the 72 s default day — and holds it still while paused (GOAL.md L7/L23, L6). M6b (GOAL.md L40) added the auto tuner: `cmd/autotune.go`'s `autoTuneLoop` runs every 10 real seconds while in auto mode with a model wired, reads `llm.HTTPClient.TakeWindow()` (the window's longest slot wait, live waiting/open counts, slot count, 503 count — reset per window) and applies `tuneDayLen`: a wait > 3 s, more waiting than slots or any 503 → +25% up to `--day-max`; nothing waited and < half the slots busy → −25% down to `--day-min`; else unchanged (`TestAutoTune` pins the values). In auto a waiting villager keeps its current action (asyncBrain's pending asks) — no fallback for slowness, only on a timeout or an invalid reply.

`POST /api/save` → `{"path": ...}` (M5b, GOAL.md L10): cmd's `save.go` writes `w.Snapshot()` — the sim's save document `{seed, tick, rng, tiles, bushes, field, villagers (each with its `job` and, goal-4 M1b, `carryWood`/`carryStone`/`carryFish`/`fishWork`, and, goal-4 M1c, `home` — the bed's building index, omitempty, nil = sleeps outside), village:{food,wood,stone,fish}, buildings[{kind,x,y,done,woodNeed,stoneNeed,work — goal-4 M1c, an open site's remaining materials and banked work, omitempty}], rocks{tile:stone}/stumps{tile:regrowTick}/treeWork{tile:ticks}/rockWork{tile:ticks} (goal-4 M1b — the rock outcrops, the stumps and the work in flight ride the save so a replay stays exact), memories[{villager, tick, kind, text, other, bushX, bushY}], relations[{villager, name, score}], decisions[{tick, villager, action, target, say, reason, source, job — job added by goal-4 M1d-pre (GOAL "Jobs"), omitempty, "" when the decision named none}], plans[{tick, villager, ok, goal, steps, source}], god[{tick, action}], rainUntil, hashes[uint64], states[uint64 — the raw StateHash per tick, added by the 2026-12-21 M6-tamper fix so a windowed replay can re-pin every tick's decision digest, not just the last]}` (goal-4 M1a: `village`/`buildings`/`villagers[].job` — the village rides the save so replay stays exact; a pre-storehouse document reads stock zero and job `none`; T1 adds `villagerCount`/`resourceScale`, omitempty, so a scaled world replays and `--load`s with its knobs; M7 adds `baseTick`, omitempty — decisions/plans/hashes cover only ticks after it, 0 = full history: an autosave holds "the decisions since the previous autosave" (GOAL L42) and `w.TrimLogs(tick)` drops the log it just wrote, so a document stays under 1 MB however long the village ran) (PLAN contract; GOAL.md L32: every decision and god action with its tick, so a replay never needs the model; `plans` added by the M6 re-verify under goal-3 plan asks (goal-3 GOAL outcome 9: every landed day plan with its tick, invalid ones too — the replay re-runs the engine's plan-arrival handler, whose triggered decision ask holds the same ask slot the live run held, so the routine layer cannot sleep a villager a tick early, `tick 2 differs`) `memories`/`relations`/`decisions[].source` added by M4 — the save-contract keys `checks/M4.sh` asserts, `LoadSave` restores them so a loaded world keeps its scores and memories; `hashes` added by M6 — the StateHash after each tick mixed with a digest of the decisions recorded that tick (the hash covers the decision log, so a tampered decision differs even when every decision is idle; StateHash itself covers memories and relation scores per GOAL L52), so a replay can report the exact first differing tick, GOAL.md L12) — under the world mutex and answers the absolute path. The path is `serve --load FILE`'s file when there is one (the round trip stays one file), else `world-save.json` in the server's cwd (gitignored). `sim.SaveDoc`/`Snapshot`/`LoadSave` keep sim pure — cmd does the file I/O; the engine records every decision in `askMany`, every `Rain()` in `godLog`, and every tick's state hash at the end of `Tick`. `serve --load FILE` continues that world where it stopped (seed/tick/needs/paths/rain restored; the stub brain restarts from the world seed); `run --save FILE` writes the save after the state line. The page's Save button posts `/api/save` and shows the path in `#saved` (GOAL.md L10).

**Plans on the page (M2a, GOAL "Day plan" + "How a person uses it").** `GET /api/state` adds per villager `plan:{goal,steps:[{action,target,why}],current}` (`current` = the step being run, −1 when none; an empty plan is `{goal:"",steps:[],current:-1}`) and top-level `model:{mode,open,waiting,avg_reply_ms,shares:{model,routine,fallback}}` — `mode` is `"stub"` with no model URL (the panel then says `stub`), else `"model"`; `shares` are the last game day's recorded decision shares from `sim.ModelShares()` (before the first day completes, the day under way); `open` counts requests sent to the model and awaiting a reply, `waiting` counts requests waiting for a free slot (the llm client's gate), and `avg_reply_ms` is the average reply time from send to reply — M4a wires these from `llm.Reporter` callbacks into `askTracker` (a synchronous brain without an HTTP gate reports its in-flight asks as open, nothing waiting). The feed's plan asks print `Name plans: <goal> (mark)` in both `run` and `/api/state`, and routine actions carry `(routine)`. `web/app.js` renders the selected villager's plan as `Plan: <goal>` plus `  1. action target — why` lines with `> ` marking the current step, and `#model` shows `stub` or `model N% · routine N% · fallback N% · open N · waiting N · N ms`. Serve's plan asks run in the background like decisions (a waiting villager keeps its current action; the plan lands at its arrival tick).

`openemergence replay FILE` (M6, GOAL.md L12/L18): cmd reads the save and calls the pure `sim.ReplaySave` — rebuilds from the seed, fires each recorded rain god when the replayed world stands on its tick, feeds each tick's recorded decisions to the engine in order and re-runs that tick's recorded plan arrivals through the engine's plan-arrival handler (a replay brain that implements `planAsyncBrain`; the model is never called), compares the replayed StateHash mixed with the digest of that tick's recorded decisions against the save's `hashes` tick by tick, and finally against the save's own world. M7 (GOAL outcome 8/L42): a windowed save (`baseTick` > 0 — an autosave holding the whole world state plus the decisions since the previous autosave) never replays history: `ReplaySave` loads the recorded world and verifies its StateHash mixed with the last window's decision digest against the last recorded hash (a tampered document differs at the save's tick); when the document carries `states` (the raw per-tick StateHashes) it first re-pins every window tick's recorded decision digest against them, so a decision shifted inside the window differs at the tick it left or joined (the 2026-12-21 M6 tamper-clause fix). Output: `state: <hex>` — the save's last per-tick hash (world state + that tick's decision digest) — + `replay ok` (exit 0) or `tick N differs` (exit 1, N = first differing tick).

## Dependencies
cmd → sim, llm, web(embed). llm → sim (view types only). sim → nothing. web → nothing (speaks HTTP JSON to cmd). Core logic never depends on the frontend.

## Tests, checks, reference data
Unit tests beside code (`*_test.go`); `internal/llm` tests use an httptest fake OpenAI server, never a real model; sim tests assert GOAL.md's numbers (144 ticks/day, needs, bush regrow, ripen times) — GOAL.md is the reference data, no external vectors. Headless checks: `run --metrics` + `replay` (outcome 2/4); `./verify.sh` gates gofmt/vet/build/test. CI + release workflows in `.github/workflows/`; `Dockerfile`, `README.md`, `CHANGELOG.md` at root; saves/metrics never committed.
