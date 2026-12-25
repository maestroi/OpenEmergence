# Walking skeleton

Thinnest path through every ARCHITECTURE.md module: cmd serve → sim.NewWorld/Tick → llm.Stub →
feed → /api/state → embedded web page.

- **verified**: Go toolchain `go1.27.0 linux/amd64` (GOAL.md needs ≥1.22).
- **verified**: M1 check passes verbatim (`M1-CHECK-PASS`); with a deliberately wrong expectation
  (`grep "seed 43"` against a `seed 42` run) it exits 1, so the check can fail.
- **verified (our build)**: `go test ./...` green — determinism (same seed → same tiles/villagers),
  tick advance, hunger≥70 asks the Brain once per villager, fallback rule per GOAL.md L29,
  /api/state shape (4096 tiles, 10 villagers, contract fields), index.html served with `<canvas>`.
- **design note**: `//go:embed` keeps the pattern path in the FS root, so the handler serves
  `fs.Sub(Web, "web")`; ARCHITECTURE.md's module boundaries are unchanged (web/ stays at repo root,
  embed var lives in the root package because embed directives must be in the importing package).
- **theory**: hunger "passes 70" implemented as `was < 70 && now >= 70`; GOAL.md L27 is ambiguous
  between > and ≥ — revisit if M2 checks disagree.
- **ruled out (2026-12-19, M1a premise)**: the M1a item check (and M1's, PLAN.md L96/L106)
  conjoins `test -f web/vendor/pixi.min.js` with `! grep -rq getContext web/` — the grep is
  recursive, so it covers `web/vendor/`. GOAL.md Constraints require committing the prebuilt
  `pixi.min.js` from the REFERENCES.md URL, and that file intrinsically contains `getContext`
  (PixiJS creates its WebGL context that way; minification preserves property names).
  Verified with real bytes: downloaded jsdelivr `pixi.js@8/dist/pixi.min.js` (919,821 bytes) →
  `grep -c getContext` = 15 lines / 43 occurrences; in a simulated correct `web/` tree
  `test -f web/vendor/pixi.min.js` passes while `grep -rq getContext web/` exits 0. The two
  conjuncts can never both hold on a correct product; stripping the string would commit a
  tampered, non-prebuilt library (GOAL violation) and break PixiJS at runtime. Needs a lead
  ruling — e.g. scope the grep to hand-written files (`! grep -rq getContext web/index.html
  web/app.js`). No workaround applied. **(Superseded: the lead's ruling landed in PLAN.md —
  the getContext assertions scope to the hand-written files, `web/vendor/` exempt by
  construction, and the M1a item check was rewritten without the recursive grep.)**
- **verified (re-check, second dispatch)**: fresh download of the same REFERENCES.md URL →
  byte-identical to the first copy (919,821 bytes, sha256
  `f049bd1ae2a586a7eb5c66ade02636149e02215f8c524d7863cdbbc5a17efbe1`), still 15 lines / 43
  occurrences of `getContext`; simulation on a correct `web/` tree: both `test -f` conjuncts
  PASS while `grep -rq getContext web/` exits 0 (matches `web/vendor/pixi.min.js`). No
  DIRECTION.md / lead ruling has arrived; stopped again per the premise-false rule, no source
  touched, `./verify.sh` → `verify: OK`.
- **verified (our build, M1a item 1 done 2026-12-19)**: vendored `web/vendor/pixi.min.js`
  (919,821 bytes, sha256 `f049bd1a…` — byte-identical to the pinned reference) + MIT
  `web/vendor/LICENSE` committed; `web/index.html` loads `/vendor/pixi.min.js` ahead of
  `/app.js`; the hand-written look-alikes are untouched and still draw the map (1280×800
  headless screenshot census >50 colors). Item check extracted verbatim from PLAN.md → rc 0;
  `serve --seed 1` prints `seed 1` + `open http://localhost:8917`. TDD: new
  `cmd/openemergence/m1a_vendor_test.go` red (`index.html does not load
  /vendor/pixi.min.js`) → green; negative control: the census assert fails on a uniform
  image (`AssertionError: map not drawn`). Learning: the PLAN.md item check text had a
  quoting bug (`\'` inside a single-quoted printf format → `)` syntax error in dash and
  bash); fixed in place to `'\''`, every assertion kept identical.
- **verified (our build, M1a rung-1 second half done 2026-12-19)**: the vendored PixiJS is
  the only renderer — `web/app.js` builds a `PIXI.Application` and draws the 64×64 map with
  `PIXI.Graphics` (names `PIXI.Text`); the canvas `getContext('2d')` drawing and the
  hand-written look-alikes are gone; `serve` still prints `seed N` + the open line.
  TDD: `cmd/openemergence/m1a2_pixi_test.go` red on the old tree (`PIXI.Application`
  missing; shim counted 0 PIXI objects) → green. Item check verbatim (quoting bug fixed
  in place like rung 1) → `item check exit: 0`, screenshot census 1,143 colors with
  226,094 grass pixels; `./verify.sh` → `verify: OK`. ARCHITECTURE/TOOLS/LESSONS updated
  for the new web/ boundary (vendored library, per the PLAN ruling). See [[Map render]].
- **verified (our build, M1b rung 2 done 2026-12-19)**: villagers are now
  `PIXI.Container` sprites (body `PIXI.Graphics` + `PIXI.Text` name over them)
  with `eventMode = 'static'` + `pointertap` (mouse click and finger tap both
  select); a full-map invisible `groundG` hit target clears the selection on an
  empty-ground tap; the canvas `resizeTo: window` with `autoDensity` +
  `resolution = devicePixelRatio`; rain drawn while `state.rain`; desktop
  layout unchanged (map left, panel right — canvas margin 0 so the window-sized
  canvas does not overflow the viewport). Item check verbatim (printf quoting
  fixed in place to the rung-1 pattern, assertions identical) → `item check
  exit: 0`, census 1227 colors / 798,014 differing px; negative control: the
  census assert fails on a uniform image. TDD: `m1b_villager_test.go` red on
  the pre-M1b tree (`eventMode`/`resizeTo` missing; shim counted 0 containers)
  → green; `./verify.sh` → `verify: OK`. oe-mapshot gained `--tap` hit-testing.
  See [[Event feed and selection]].
- **verified (our build, M1 MVP complete 2026-12-19)**: the item check passes
  verbatim (printf quoting bug fixed in place to the rung-1 pattern, assertions
  identical) → `item check exit: 0`; census 1227 colors / 225,986 grass px —
  map + 10 named villagers drawn with PixiJS objects, vendor pixi.min.js +
  MIT LICENSE committed, no package.json, no runtime CDN URL, no getContext in
  the hand-written files. New gate `cmd/openemergence/m1_mvp_test.go`
  (TestM1MvpVillage: no package.json, no CDN URL in served pages, 10 uniquely
  named villagers); negative control — stray package.json → FAIL; census
  negative control — uniform image → `AssertionError: map/villagers not
  drawn`. `./verify.sh` → `verify: OK`.
- **verified (our build, M1b rung 2a done 2026-12-19)**: the GOAL routine layer —
  engine eat/sleep without the model (eat above hunger 70 with food carried;
  sleep 22:00–06:00 or below energy 15; 06:00 wakes), feed mark `(routine)`
  (llm.SourceMark), `routine` class count; routines never touch the plan and
  record no decision (a replay re-runs them from the same state). TDD:
  `internal/sim/m1b_rules_test.go` red on 231cfba ("the feed must mark every
  routine sleep (routine), got 0 of 10") → green. Item check verbatim → rc 0
  (@1440: survivors 10, routine 162); M4 10/10 @10000; asks per_day 132.2
  (HEAD 150.9 — the ≤80/day cap is M1b-2's G3M1 gate, red by design).
  **ruled out (our build, measured)**: the dropped attempt-1 patch's full
  engine rebuild — M4 7/10 @10000 (gather-failure, M1's rung per the item's
  scope guard) and M5 rain 90 < dry 104 inverted; the `EnergyWakeAt=50`
  nap-wake — ablation @2000 seed 1 harvests rain/dry: HEAD 111/87, full
  routine 93/97 (inverted), nap-wake removed 111/100, so the shipped layer
  drops it (a nap ends at the next scheduled event, M1a's rhythm). The
  routine loop runs after goal-2's ask edges and covers only the villagers
  no ask reached that tick (GOAL L27 "anything else is routine"); M1b-2's
  ask rules retire the overlapping edges. See [[Spawn night sleep]].
- **verified (our build, M1b-1 guard fixed 2026-12-19)**: the guard's `sh checks/M6.sh` failure ("replay of the serve save exited non-zero", `tick 80 differs`) was the replay's idle fallback resetting villagers' actions one tick before serve's arrival-tick decisions landed — fixed by withholding the unrecorded ask (pending semantics); see [[Save and load]] § Replay. M6.sh all PASS, item check verbatim rc 0, `./verify.sh` OK on the committed tree.
- **verified (our build, goal-5 M1 done 2026-12-23, a536667)**: the goal-5 admin panel shows —
  `web/index.html` carries `<aside id="admin">` with sections `admin-rules`, `admin-world`,
  `admin-brain`, `admin-saves`: a desktop side panel (flex column beside `#village-shell`) and a
  phone tab (`#adminToggle` in the nav toggles `body.admin-open`, a fixed overlay under the 104px
  phone header; hidden by default in the ≤699px query). Live wiring, not dead markup: brain mode
  and storehouse stock poll the same `/api/state` the map polls (`s.model.mode`, `s.village.*`),
  and the Saves section's button POSTs the existing `/api/save`. The `/api/admin/*` action
  endpoints are the M2a–M2c items' contract, deliberately not built here. TDD:
  `cmd/openemergence/g5_m1_admin_panel_test.go` red pre-change (`the page has no <aside
  id="admin">`) → green; `sh checks/G5M1.sh` rc 0 (aside+sections PASS, map draws through the
  real app.js — 63 graphics/5269 stage children, tick 0→2); negative control: stashed
  `web/index.html` → the check dies `the page has no <aside id="admin">` rc 1, restored.
- **verified (our build, goal-5 M2b World controls done 2026-12-23)**: the admin panel's World
  section acts on the live village from the browser — buttons `#admin-add-food/wood/stone/fish`,
  `#admin-villager-add`, `#admin-villager-feed` (feeds app.js's top-level `selected`, fallback id
  0) and `#admin-rain` POST `/api/admin/storehouse|villager|rain` and each answers through
  `#admin-world-note` (label — done / refused / failed). TDD:
  `cmd/openemergence/g5_m2b_world_controls_test.go` red pre-change → green. Browser probe
  `checks/G5M2b.sh` (playwright-core + chromium-1260, world paused so the clicks are the only
  stock changes) clicked all 7: food 20→40, wood 10→30, stone 0→20, fish 0→20, villagers 20→21,
  rain true, 7 `admin:` lines; negative control: stashed `web/index.html` → `FAIL: the browser
  clicks failed` rc 1, popped. See [[Walking skeleton]] §M1 bullet for the panel scaffold.
- **verified (our build, goal-7 M1a walking skeleton done 2026-12-25)**: `run` now ends its report
  with `stage: wooden camp` / `quarry pits: 0` / `workshops: 0` / `tools: 0` (fresh world, seed 1
  @144 — sim `StageName()`/`BuildingCount("quarry"|"workshop")`/`Tools()` stub 0 until M4a), and
  `/api/state`'s village block carries `"tools": 0` beside food/wood/stone (villageJSON.Tools,
  stateOf fills it). TDD `cmd/openemergence/g7_m1a_skeleton_test.go` red first (no stage line, no
  tools key) → green. Collision found and fixed in the same increment: goal-6 M2a's feed-name
  regex `^([A-Za-z]+): [a-z_]+ ` matched the new `stage: wooden camp` line as a "feed villager"
  (TestG6M2aFocusLine red); the regex now skips the reserved report keyword `stage` (assertion
  unchanged for real feed lines). Item check verbatim → rc 0; `./verify.sh` → OK.
