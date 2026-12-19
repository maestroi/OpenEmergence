# CHECKS — ground-truth checks that run today (exit 0 = pass)

Goal-2 yardsticks (PLAN.md `[checks]` ruling): one `checks/M<m>.sh` per
ACCEPTANCE milestone, headless, no human action; artifacts under
`/tmp/opencode`, text report to `$(git rev-parse --git-dir)/openloop-evidence/M<m>.txt`.
Goal 1's `checks/M1–M8.sh` are retired with this rewrite (archived in git
history and `goals/01-…/`); nothing tests PLAN.md or the loop's own files.
Exception (done-gate regression, 2026-12-19): `checks/M8.sh` is revived as a
goal-2 delivery-plumbing yardstick — the gate entries "plan M8 CI, Docker and
docs" (`sh checks/M8.sh`) and the [checks] rung (`test -f checks/M8.sh`)
require it to exist and pass, so the layout that deleted it is changed back
(NOTES.md records which). One stale gate entry is retired below; the
delivery-plumbing entry cannot be retired (its name ends in a space that
`retired()` trims away, so no CHECKS.md bullet can match it — NOTES.md), and
instead ci.yml's layout changed so its `! grep -q "checks/M"` holds while
GOAL's "Done means" terrain + slow-model steps stay in CI.
No check pushes a tag, merges a PR or publishes a release (PLAN Rulings).

`sh checks/M1.sh` is **green against the current build** (M1 closed) and can
fail — seen: a sabotaged copy (app.js without `PIXI.Application`) exits 1
(`FAIL: app.js has no PIXI.Application`), and a uniform-image census exits 1
(`FAIL: census: map not drawn`).

`sh checks/M5.sh`…`sh checks/M7.sh` are **red until their milestone closes**
and then gate them — each assertion compares against GOAL.md/ACCEPTANCE.md
reference values (terrain rule tests, save-contract keys, source marks,
manifest version), never against this program's own output. Each was seen to
fail on the current tree for its milestone's missing feature.

Goal-3 yardsticks (PLAN.md `[checks]` ruling, 2026-12-19):
`checks/G3M1.sh`…`checks/G3M8.sh`, one per goal-3 ACCEPTANCE milestone —
headless, fake OpenAI-compatible servers only (never a real model),
`tools/oe-probe` for serve jobs, playwright for page geometry, artifacts under
`/tmp/opencode`, reports to `.git/openloop-evidence/G3M<m>.txt` (goal 2's
`M<m>.txt` evidence untouched). All 8 are **red on the pre-goal-3 tree** and
gate their milestones; each asserts GOAL/ACCEPTANCE reference values (≤80 asks
per game day, 8-slot `/props` cap, `max_tokens` 300/600, share thresholds,
3 game days, <1 MB autosaves, 390×844 name boxes). Seen to fail on the current
tree: G3M1 `FAIL: metrics lack asks:{decision,plan,total,per_day}`; G3M2
`TestPlanSurface missing`; G3M3 `TestRequestFields missing`; G3M4
`TestModelPanel missing`; G3M5 `villagers starved against the careless model`;
G3M6 `TestAutoPace missing`; G3M7 `TestAutosaveResume missing`; G3M8
`ci.yml lacks the outcome gate TestPlanSteps` (NOTES.md records the runs).
Goal 2's `checks/M1..M8.sh` + `donegate.sh` stay green and untouched
(ACCEPTANCE: "goal 3 must keep passing them"); nothing tests PLAN.md or the
loop's own files.

- **M1 yardstick script** (M1): `sh checks/M1.sh` (exit 0 = pass. Vendored `web/vendor/pixi.min.js` + MIT LICENSE, no `package.json`, no `getContext`/CDN URL in the hand-written `web/index.html`/`web/app.js`, `PIXI.Application/Graphics/Text/Container` in `app.js`; `serve --seed 1` prints `seed 1` + the open line, `/api/state` carries 10 named villagers; headless-Chrome census counts grass/tree/water tile pixels — a colour count alone cannot see the map; SIGTERM closes the port)
- **M2 yardstick script** (M2): `sh checks/M2.sh` (exit 0 = pass — M2 closed, green on this tree 2026-12-19. `viewport` meta; playwright-core at 390×844: no horizontal scroll, every button ≥44 CSS px, map fills the width, order map/controls/selected/feed, touch tap selects a villager and empty-ground tap clears; at 1280×800 map-left/panel-right. Seen to fail on the pre-M2 tree: `tap on Mira did not select it (sel: "")` — the full-viewport canvas put the tap math off-tile. ci.yml re-runs it wherever the playwright machinery exists)
- **M3 yardstick script** (M3): `sh checks/M3.sh` (exit 0 = pass — M3 closed, green on this tree 2026-12-19. `go test ./internal/sim -run Terrain -v` must PASS TestTerrainLakes/River/NoLoneWater/Forests/Bushes/Reachable (GOAL "Terrain" rules, seeds 1–20 — a missing test is a FAIL, `go test` alone would exit 0 on none); `run --ticks 0 --metrics` reports terrain counts (`terrain:{grass,tree,water}`); served map census shows water/forest tile pixels — seen: water 28080, tree 31968. Seen to fail on the pre-M3 tree: `FAIL: go test Terrain: TestTerrainLakes missing or not passing` (HEAD worktree run). ci.yml re-runs it wherever the chrome-headless-shell/PIL machinery exists)
- **M4 yardstick script** (M4): `sh checks/M4.sh` (exit 0 = pass — M4 closed, green on this tree 2026-12-19. Unit gates sim `TestMemory*`/`TestRelation*` + cmd `TestMemory*` must PASS; `run --seed 1 --ticks 10000` ends all 10 alive (seen: 9/10 before the foraging fix — Oskar's seeking-food spiral); save covers `memories` (non-empty), `relations` with a pair ≥30, every `decisions[].source`, ≥1 `give`; empty-bush failed gathers fewer than `--no-memory` — measured 71 vs 1508, no-memory run >0. ci.yml re-runs it)
- **M4 full-milestone test** (M4): `go test ./cmd/openemergence -run TestM4FullMilestone -count=1` (exit 0 = pass — green on this tree 2026-12-19. After a 10000-tick stub run (seed 1) asserts GOAL outcome 4's reference values: all 10 alive, ≥1 friend pair (score ≥30), ≥1 `give` decision, and the save document carries non-empty `memories`, `relations` with a score ≥30 and a `source` on every decision (PLAN save contract). Seen to fail before the implementation: build failure (`doc.Memories undefined`, `doc.Relations undefined`, `d.Source undefined` — the save keys did not exist); seen to fail at runtime on the old foraging behaviour: `all 10 villagers must survive 10000 ticks (stub, seed 1); dead: [Oskar]`)
- **M4a memory unit gate** (M4a): `go test ./internal/sim -run 'Memory' -count=1 -v | grep -q '^--- PASS' && go test ./cmd/openemergence -run 'Memory' -count=1 -v | grep -q '^--- PASS'` (exit 0 = pass — M4a closed, green on this tree 2026-12-19. sim `TestMemory*` asserts GOAL "Memory" reference values: cap 20 with oldest dropped first, the eight kinds (meal, meeting, speech, empty bush + tile, rain, food received, berries taken from a walked-to bush, death seen) and the model view = 8 newest + every memory about adjacent villagers; cmd `Test*Memory*` asserts `/api/state` `memories[]` newest-first ≤20 with the stub's tick-50 meal among them, and the real `web/app.js` panel shows memories newest-first via `tools/oe-mapshot`. Seen to fail before the implementation: sim `undefined: Memory` build failure and cmd "after 60 ticks at least one villager must carry memories"; the `-v | grep -q '^--- PASS'` guard also fails the bare `-run 'Memory'` exit-0 "no tests to run" trap)
- **M4b relationships unit gate** (M4b): `go test ./internal/sim -run 'Relation' -count=1 -v | grep -q '^--- PASS'` (exit 0 = pass — green on this tree 2026-12-19. sim `TestRelation*` asserts GOAL "Relationships" reference values: every pair starts at 0 within −100..100, talking +5 both sides, receiving food +15 one-sided (receiver→giver only), stolen last berries −10 one-sided (walker→taker only), friend ≥30 / rival ≤−30 with neither at ±29, clamping at both ends, and the model view carrying both sides' scores of adjacent villagers; cmd `TestM4b*` asserts `/api/state` `relations[]` `{name,score,kind}` matching the sim's scores after a 10000-tick stub run and the real `web/app.js` panel listing friend/rival lines via `tools/oe-mapshot`; llm `TestRelationPrompt*` asserts the user prompt carries the adjacent scores. Seen to fail before the implementation: `w.Relation undefined (type *World has no field or method Relation)` build failure in sim, llm and cmd; the `-v | grep -q '^--- PASS'` guard also fails the bare `-run 'Relation'` exit-0 "no tests to run" trap)
- **M4c give + stub-memory unit gate** (M4c): `go test ./internal/sim -run 'Give|StubMemory' -count=1 -v | grep -q '^--- PASS' && go build -o /tmp/opencode/oe-m4c ./cmd/openemergence && /tmp/opencode/oe-m4c run --seed 1 --ticks 200 --no-memory | grep -q "^survivors:"` (exit 0 = pass — green on this tree 2026-12-19. sim `TestGive*` asserts GOAL "Relationships" reference values: give hands exactly 1 carried item to an adjacent villager, receiver's score of the giver +15 one-sided, "received food" memory names the giver; refused with nothing carried / no one adjacent / a receiver at the carry cap moves nothing and scores nothing. `TestStubMemory*` asserts GOAL "Memory": `SetMemory(false)` (`run --no-memory`) records nothing and gives the view no memories/skip set; a bush found empty is in `VillagerView.EmptyBushes` while the finding is ≤36 ticks old (`EmptyBushSkipTicks`) and `AdjacentEmptyBush` hides it then, stale after; memory off leaves every adjacent empty bush visible. cmd `TestM4cNoMemoryRun`: `run --seed 1 --ticks 200 --no-memory` exits 0 printing `seed 1` + `survivors:`; llm `TestStubGivesWhenFriendHungry`/`TestStubTriesAdjacentEmptyBush` pin the stub rules (give needs carry ≥3 AND friend hunger >70 — each condition necessary, eat first; a hungry villager tries an offered empty bush). Seen to fail before the implementation: sim build failure (`w.SetMemory undefined`, `v.EmptyBushes undefined`, `undefined: EmptyBushSkipTicks`), llm build failure (`unknown field AdjacentFriendHunger`), cmd `run --no-memory` flag-parse exit 2 — the `-v | grep -q '^--- PASS'` guard also fails the bare `-run` exit-0 "no tests to run" trap)
- **M5 yardstick script** (M5): `sh checks/M5.sh` (exit 0 = pass — green on this tree 2026-12-19. Unit gates llm `Parallel/Timeout/SlowServer/JsonObject/Reasoning/Prose/Fallback` + cmd `Paced/Parallel/Thinking/SourceMark` (literal names — the false-green-proof gates); fake OpenAI server answering after 3 s (never a real model): clock keeps ~2 ticks/s at 1× (measured 10 ticks in 5 s), ≤2 requests open at once, every request sends `response_format {"type":"json_object"}`, feed marks `(model)`; a prose server's reply triggers `(fallback` in the feed. Seen to fail before the implementation: build failures (`w.SourceCounts undefined`, `c.Parallel undefined`, `undefined: newAsyncBrain` — the flags/background asks did not exist); the first green-attempt run also died on `FAIL: port 8976 already in use` (a stale `oe-m2-head serve` — killed by exact PID, then rc 0))
- **M6 yardstick script** (M6): `sh checks/M6.sh` (exit 0 = pass. Save from `serve` against a fake model covers `memories`/`relations`/`decisions[].source`/per-tick `hashes`; `replay` prints `replay ok` + the save's last per-tick hash and the fake's request count does not grow during the replay window — serve is paused first, so the count is attributable to the replay process alone and the model is never called; `serve --load` continues; a tampered save prints `tick N differs` exit 1 — the per-tick hashes cover the decision log, so even an all-idle tamper is caught). Closed 2026-12-19: `M6.sh: PASS (all checks)` rc 0. The recorded red `FAIL: replay called the model (requests 500 -> 650)` was the window measuring serve's own background traffic (PLAN M6 ruling: repaired in place keeping intent); replay was decision-only all along (wiki [[Save and load]] § Replay)
- **M7 yardstick script** (M7): `sh checks/M7.sh` (exit 0 = pass. ci.yml parses and carries goal-1 steps + the terrain check + the slow-model test; release.yml carries tag-vs-VERSION, `GOOS=linux … -trimpath` build and CHANGELOG-notes steps (proven locally — no tag push); `VERSION` says 0.2.0 + CHANGELOG `## 0.2.0`; README covers phone/memory/relationships/give/`--llm-parallel`/`--llm-timeout`/llama-server; no binaries/saves/metrics committed; `./verify.sh` passes; a local build prints the manifest version). Closed 2026-12-19: `M7.sh: PASS (all checks)` rc 0 — the recorded red "VERSION says 0.1.0, must say 0.2.0" fixed by the bump (TDD: `cmd/openemergence/m7_version_test.go` red on `0.1.0\n`); release.yml's steps reproduced locally (linux build prints 0.2.0, the awk CHANGELOG extraction yields the 26-line `## 0.2.0` section, tag `v0.2.0` matches the manifest — no tag pushed). ci.yml carries the M7 yardstick step (guarded on PyYAML)

- **M8 delivery-plumbing yardstick** (M8): `sh checks/M8.sh` (exit 0 = pass — revived by the done-gate regression 2026-12-19; green on this tree. Dockerfile two-stage static `-trimpath` build reproduced on a fresh `git clone` (docker daemon unavailable, LESSONS) printing the VERSION manifest via `--version`; ci.yml + release.yml parse as YAML and carry push/pull_request/setup-go/verify.sh + the GOAL "Done means" terrain and slow fake-model steps (invoked directly — the delivery-plumbing gate entry forbids `checks/M` in ci.yml, NOTES.md); README covers `openemergence serve/run/replay`, Pause/Rain/Save, llama-server and the rules; TRY-IT.md has numbered steps; `git status` clean after the run. Seen to fail on deliberately wrong inputs: Dockerfile deleted → `FAIL: Dockerfile missing` rc 1; README `Pause`/`llama` stripped → `FAIL: README does not cover 'Pause'` rc 1 — on a /tmp copy, never this tree)
- **plan [checks] The yardstick before the work: rewrite `checks/M1.s** retired (superseded by M2 yardstick script): its check demands `! sh checks/M2.sh` — M2's yardstick red — written when M2 was still open; M2 closed green 2026-12-19 and GOAL.md "Success looks like" 2 requires "It works on a phone: a headless browser at 390×844 shows the phone layout above with the whole map visible, no horizontal scrolling", so that clause can never hold on the correct product. Holds only while the M2 yardstick passes.
- **done-gate yardstick script** (checks): `sh checks/donegate.sh` (exit 0 = pass — green on this tree 2026-12-19. Re-runs the entire delivery-plumbing done-gate in one backtick-free entry: `sh checks/M1.sh`; the M1–M8 syntax-then-run ladder (`test -f checks/M$m.sh && sh -n checks/M$m.sh`, m=1..8) + `sh checks/M1.sh`; `sh checks/M8.sh`; the M1–M7 syntax ladder + `sh checks/M1.sh && sh checks/M2.sh` — the `[checks]` rewrite entry's retired `! sh checks/M2.sh` demand is superseded by the M2 yardstick, green on this tree per GOAL "Success looks like" 2; ci.yml parsed as YAML + push/pull_request/setup-go/verify.sh greps + `! grep "checks/M"`. The first failing assertion fails the script (nothing weakened: same yardstick scripts and ci.yml); text report to `.git/openloop-evidence/donegate.txt`. Seen to fail on a deliberately wrong input: /tmp copy with `checks/M8.sh` deleted → `FAIL: checks/M8.sh missing` rc 1. TDD: `cmd/openemergence/donegate_test.go` red before the script existed (`sh: 0: cannot open checks/donegate.sh: No such file`))

Weak-check note (2026-12-19): the yardsticks above assert GOAL/ACCEPTANCE
reference values and are not weak. The one weak item check found was
`[devops] Release prep`'s (PLAN.md) — a CHANGELOG-header grep alone, which
passes while the README still lacks goal-2 coverage; strengthened in PLAN.md to
grep the README's phone/memory/relationships/give/`--llm-parallel`/`--llm-timeout`/
llama-server coverage.
Weak-check note 2 (2026-12-19): the bare `go test -run '…'` rung checks in
PLAN.md (M4a/M4b/M4c/M5a/M5b) were exit-0-on-"no tests to run" — the recorded
false green that falsely closed M3a/M3b — so they are strengthened inline in
PLAN.md with `-v | grep -q '^--- PASS'`, which fails on an empty test set. The
yardstick scripts above are unaffected.
Weak-check note 3 (2026-12-19): M5a's rung check passed vacuously even with
that guard — its `go test -run 'Parallel|Timeout|SlowServer'` regex matched
goal-1 tests (`TestM7ClientTimeoutFallsBack`, `TestPacedHandlerAdvances`), so
≥1 PASS came from zero new tests and the loop ticked M5a `[x]` while
`--llm-parallel`/`--llm-timeout` exist in no `*.go` file. Ruled (PLAN §
Rulings): the work is folded into the open M5 item; `sh checks/M5.sh`'s
literal-name gates are the real gate and cannot pass vacuously.
