# CHECKS — ground-truth checks that run today (exit 0 = pass)

Goal-2 yardsticks (PLAN.md `[checks]` ruling): one `checks/M<m>.sh` per
ACCEPTANCE milestone, headless, no human action; artifacts under
`/tmp/opencode`, text report to `$(git rev-parse --git-dir)/openloop-evidence/M<m>.txt`.
Goal 1's `checks/M1–M8.sh` are retired with this rewrite (archived in git
history and `goals/01-…/`); nothing tests PLAN.md or the loop's own files.
No check pushes a tag, merges a PR or publishes a release (PLAN Rulings).

`sh checks/M1.sh` is **green against the current build** (M1 closed) and can
fail — seen: a sabotaged copy (app.js without `PIXI.Application`) exits 1
(`FAIL: app.js has no PIXI.Application`), and a uniform-image census exits 1
(`FAIL: census: map not drawn`).

`sh checks/M4.sh`…`sh checks/M7.sh` are **red until their milestone closes**
and then gate them — each assertion compares against GOAL.md/ACCEPTANCE.md
reference values (terrain rule tests, save-contract keys, source marks,
manifest version), never against this program's own output. Each was seen to
fail on the current tree for its milestone's missing feature.

- **M1 yardstick script** (M1): `sh checks/M1.sh` (exit 0 = pass. Vendored `web/vendor/pixi.min.js` + MIT LICENSE, no `package.json`, no `getContext`/CDN URL in the hand-written `web/index.html`/`web/app.js`, `PIXI.Application/Graphics/Text/Container` in `app.js`; `serve --seed 1` prints `seed 1` + the open line, `/api/state` carries 10 named villagers; headless-Chrome census counts grass/tree/water tile pixels — a colour count alone cannot see the map; SIGTERM closes the port)
- **M2 yardstick script** (M2): `sh checks/M2.sh` (exit 0 = pass — M2 closed, green on this tree 2026-12-19. `viewport` meta; playwright-core at 390×844: no horizontal scroll, every button ≥44 CSS px, map fills the width, order map/controls/selected/feed, touch tap selects a villager and empty-ground tap clears; at 1280×800 map-left/panel-right. Seen to fail on the pre-M2 tree: `tap on Mira did not select it (sel: "")` — the full-viewport canvas put the tap math off-tile. ci.yml re-runs it wherever the playwright machinery exists)
- **M3 yardstick script** (M3): `sh checks/M3.sh` (exit 0 = pass — M3 closed, green on this tree 2026-12-19. `go test ./internal/sim -run Terrain -v` must PASS TestTerrainLakes/River/NoLoneWater/Forests/Bushes/Reachable (GOAL "Terrain" rules, seeds 1–20 — a missing test is a FAIL, `go test` alone would exit 0 on none); `run --ticks 0 --metrics` reports terrain counts (`terrain:{grass,tree,water}`); served map census shows water/forest tile pixels — seen: water 28080, tree 31968. Seen to fail on the pre-M3 tree: `FAIL: go test Terrain: TestTerrainLakes missing or not passing` (HEAD worktree run). ci.yml re-runs it wherever the chrome-headless-shell/PIL machinery exists)
- **M4 yardstick script** (M4): `sh checks/M4.sh` (exit 0 = pass when M4 closes. Unit gates sim `TestMemory`/`TestRelation` + cmd `TestMemory`; `run --seed 1 --ticks 10000` ends all 10 alive; save covers `memories`, `relations` with a pair ≥30, `decisions[].source`, ≥1 `give`; empty-bush failed gathers fewer than `--no-memory` (counted from feed `empty` lines, the no-memory run must have >0). Red today: no Relation tests, save lacks memories/relations (the Memory unit tests landed with M4a; M4 still needs give/relations/save coverage)
- **M4a memory unit gate** (M4a): `go test ./internal/sim -run 'Memory' -count=1 -v | grep -q '^--- PASS' && go test ./cmd/openemergence -run 'Memory' -count=1 -v | grep -q '^--- PASS'` (exit 0 = pass — M4a closed, green on this tree 2026-12-19. sim `TestMemory*` asserts GOAL "Memory" reference values: cap 20 with oldest dropped first, the eight kinds (meal, meeting, speech, empty bush + tile, rain, food received, berries taken from a walked-to bush, death seen) and the model view = 8 newest + every memory about adjacent villagers; cmd `Test*Memory*` asserts `/api/state` `memories[]` newest-first ≤20 with the stub's tick-50 meal among them, and the real `web/app.js` panel shows memories newest-first via `tools/oe-mapshot`. Seen to fail before the implementation: sim `undefined: Memory` build failure and cmd "after 60 ticks at least one villager must carry memories"; the `-v | grep -q '^--- PASS'` guard also fails the bare `-run 'Memory'` exit-0 "no tests to run" trap)
- **M4b relationships unit gate** (M4b): `go test ./internal/sim -run 'Relation' -count=1 -v | grep -q '^--- PASS'` (exit 0 = pass — green on this tree 2026-12-19. sim `TestRelation*` asserts GOAL "Relationships" reference values: every pair starts at 0 within −100..100, talking +5 both sides, receiving food +15 one-sided (receiver→giver only), stolen last berries −10 one-sided (walker→taker only), friend ≥30 / rival ≤−30 with neither at ±29, clamping at both ends, and the model view carrying both sides' scores of adjacent villagers; cmd `TestM4b*` asserts `/api/state` `relations[]` `{name,score,kind}` matching the sim's scores after a 10000-tick stub run and the real `web/app.js` panel listing friend/rival lines via `tools/oe-mapshot`; llm `TestRelationPrompt*` asserts the user prompt carries the adjacent scores. Seen to fail before the implementation: `w.Relation undefined (type *World has no field or method Relation)` build failure in sim, llm and cmd; the `-v | grep -q '^--- PASS'` guard also fails the bare `-run 'Relation'` exit-0 "no tests to run" trap)
- **M5 yardstick script** (M5): `sh checks/M5.sh` (exit 0 = pass when M5 closes. Unit gates llm `Parallel/Timeout/SlowServer/JsonObject/Reasoning/Prose/Fallback` + cmd `Paced/Parallel/Thinking/SourceMark`; fake OpenAI server answering after 3 s (never a real model): clock keeps ~2 ticks/s at 1×, ≤2 requests open at once, every request sends `response_format {"type":"json_object"}`, feed marks `(model)`; a prose server's reply triggers `(fallback` in the feed. Red today: unit tests missing)
- **M6 yardstick script** (M6): `sh checks/M6.sh` (exit 0 = pass when M6 closes. Save from `serve` against a fake model covers `memories`/`relations`/`decisions[].source`/per-tick `hashes`; `replay` prints `replay ok` + the save's last hash and the fake's request count does not grow (the model is never called); `serve --load` continues; a tampered save prints `tick N differs` exit 1. Red today, recorded 2026-12-19: `FAIL: save does not cover memories/relations/source/hashes`)
- **M7 yardstick script** (M7): `sh checks/M7.sh` (exit 0 = pass when M7 closes. ci.yml parses and carries goal-1 steps + the terrain check + the slow-model test; release.yml carries tag-vs-VERSION, `GOOS=linux … -trimpath` build and CHANGELOG-notes steps (proven locally — no tag push); `VERSION` says 0.2.0 + CHANGELOG `## 0.2.0`; README covers phone/memory/relationships/give/`--llm-parallel`/`--llm-timeout`/llama-server; no binaries/saves/metrics committed; `./verify.sh` passes; a local build prints the manifest version. Red today: VERSION 0.1.0, CI lacks the new steps)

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
