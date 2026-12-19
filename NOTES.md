# Notes (older entries: NOTES-archive.md)

## [devops] Delivery plumbing (2026-12-19)

- `.github/workflows/ci.yml` (push + pull_request): checkout → setup-go from
  go.mod → cache `~/.cache/go-build` + module cache → `./verify.sh` (gofmt,
  vet, build, test). Only today-green steps: verify.sh run locally first →
  `verify: OK`. M8's replay steps belong to the M8 session.
- `.github/workflows/release.yml` (push `v*` tag): tag must equal
  `v$(cat VERSION)` (manifest of record) → `GOOS=linux GOARCH=amd64 go build
  -trimpath -o openemergence-linux-x86_64 ./cmd/openemergence` → awk extracts
  the CHANGELOG.md `## <version>` section (stops at next `##`) as notes →
  softprops/action-gh-release@v2 publishes with `contents: write`. Each step
  run locally: match v0.1.0 accepted / v0.2.0 rejected; build → ELF x86-64,
  `--version` → 0.1.0; extraction → the 0.1.0 section verbatim.
- YAML: `python3 -c "import yaml,...safe_load..."` both workflows → OK.
  actionlint NOT installed on this machine (`command -v actionlint` → exit 1).
- `CHANGELOG.md` created with the `## 0.1.0` section (release notes source);
  `README.md` with install (Releases asset / `go build`) + run (`serve`)
  instructions. No source, tests or verify.sh touched; nothing pushed, no tag
  created. Suggested tag for a human: **`v0.1.0`**.
- Item check verbatim (files + YAML parse + build + `--version` + fresh clone
  `go build -C`) → exit 0, `ITEM CHECK: PASS`.
- Fresh-clone proof — followed README alone in `git clone . $(mktemp -d)`:

```
$ git clone -q . /tmp/opencode/tmp.bnGfyb9Fn3/openemergence
$ go build -o openemergence ./cmd/openemergence   # README: build from source
build exit: 0
$ ./openemergence serve --seed 42 --port 8911    # README: run (8911; 8080 is the OpenLoop harness)
seed 42
open http://localhost:8911
$ curl -sf http://localhost:8911/ | head -c 120
<!doctype html>
<html>
<head>
<meta charset="utf-8">
<title>OpenEmergence</title>
<style>
body { margin: 0; background:
$ curl -sf http://localhost:8911/api/state | ... 
villagers: 10 tiles: 4096
$ kill <pid>; curl --max-time 2 http://localhost:8911/
port refuses after kill: 7
$ ./openemergence --version
0.1.0
$ git status --porcelain                          # binary ignored, clone clean
clone git status clean: 0
```
- [qa] QA-PASS [devops] Delivery plumbing — all claims real, goal met; no tag created (ruling respected), tree clean. | - `./verify.sh` → `verify: OK` exit 0; item check verbatim (PLAN.md L89: files + YAML parse + build + `--version | grep -qxF $(cat VERSION)` + fresh-clone `go build -C`) → exit 0. | - Fresh clone followed README alone: build exit 0; `serve --seed 42 --port 8911` → `seed 42` / `open http://localhost:8911`; curl `/` → HTML, `/api/state` → villagers: 10 tiles: 4096; kill → port refuses (exit 7); `--version` → 0.1.0; clone git status clean — matches NOTES verbatim. | - Release steps locally: tag check v0.1.0 accepted, v0.2.0 rejected (exit 1, "does not match VERSION manifest"); GOOS=linux GOARCH=amd64 build → ELF x86-64, `--version` → 0.1.0; awk extraction byte-identical to CHANGELOG `## 0.1.0` section; YAML safe_load both OK; `command -v actionlint` → exit 1, as noted. | - Diff 5c366ff..47d545e = 4 new files only (ci.yml, release.yml, CHANGELOG.md, README.md): no source/test/verify.sh touched, as claimed. ACCEPTANCE: M1 gate holds; M8 partially touched (CI/release/CHANGELOG/README exist) but Dockerfile absent and replay steps deferred — not claimed met, consistent. No input/timing changes; `--version` exercised on the real binary.

## M2a Headless run — green
- TDD: `internal/sim/m2a_test.go` (movement avoids water/trees; eating lowers hunger/consumes carry) seen RED on the old tree (`no villager moved`; `Mira still carries 3`), GREEN after the engine rework. Dead end: `w.bushAt[j] >= 0` on a missing map key reads zero value 0 → infinite villager-start loop; fixed with `isBush` existence check.
- Evidence: `go build -o /tmp/opencode/oe-m2a ./cmd/openemergence && /tmp/opencode/oe-m2a run --seed 1 --ticks 600 | grep -q "^survivors: 10$"` → exit 0; log: first line `seed 1`, 786 feed lines (eat 189, gather 159, move_to 139, sleep 137, idle 104, talk 58), `survivors: 10`, `state: 49bd780c1a4282d3`; same seed twice → identical hash; `./verify.sh` → `verify: OK`; `sh checks/M1.sh` → PASS (no regression); controls: old tree `unknown command "run"` exit 1, `survivors: 9` expectation exit 1. Info: `run --seed 1 --ticks 10000` → `survivors: 10` too (M2c's number, not claimed).
- [qa] QA-PASS M2a headless run — all NOTES/commit claims match real output; tree clean. | - `go build -o /tmp/opencode/oe-m2a ./cmd/openemergence && ... run --seed 1 --ticks 600 | grep -q "^survivors: 10$"` → exit 0; log: first line `seed 1`, 786 feed lines (eat 189, gather 159, move_to 139, sleep 137, idle 104, talk 58 — exact match), `survivors: 10`, `state: 49bd780c1a4282d3` as claimed; same seed twice byte-identical; feed reasons short ("Mira: idle (nothing urgent)"), wrong-expectation control `grep -q "^survivors: 9$"` → exit 1; old tree had no `run` case (grep of 36ecf44 main.go → 0), as claimed. | - `./verify.sh` → `verify: OK` exit 0; `sh checks/M1.sh` → `M1.sh: PASS (all checks)` exit 0 (no M1 regression); info claim `run --seed 1 --ticks 10000` → `survivors: 10` (state 2efcc81a7eb4af64) holds, not claimed as M2. | - GOAL/ACCEPTANCE features touched: headless `run --seed/--ticks` (GOAL L12) exercised with real flags end-to-end (seed line, event feed, survivors, state hash). M2 partially touched (determinism + short reasons proven); its --metrics/--llm/--rain-at/--save parts not delivered and not claimed — consistent with M2a scope. No UI/input/timing changes; `--version`/serve untouched (M1.sh covers). Minor bookkeeping: NOTES says old-tree `run` control "exit 1"; the old binary itself exits 2 (unknown command) — exit 1 is the grep-pipeline result; immaterial.

## tool: `tools/oe-probe` — green
- TDD: red first — item check with the tool missing → exit 127 (`tools/oe-probe: No such file or directory`); after writing `tools/oe-probe`, the verbatim item check `tools/oe-probe /tmp/opencode/oe-probe-bin serve --seed 1 --port 8940 -- /tmp/opencode/oe-probe-ok.sh && ! tools/oe-probe /tmp/opencode/oe-probe-bin serve --seed 1 --port 8941 -- /tmp/opencode/oe-probe-bad.sh` → exit 0 (positive probe passes; bad-assertion probe exits 1, negated); controls: `/bin/true` as BIN → exit 1 (fails fast, child log printed), same port probed twice back-to-back → exit 0 (port closes after SIGTERM); `./verify.sh` → `verify: OK`. Evidence: `.git/openloop-evidence/oe-probe.txt`.
- Dead end: first evidence draft echoed stale `$?` (mkdir/echo statuses, not the commands') — rewrote it running each command inside the report block; `$?` must immediately follow the command it reports.
- [qa] QA-PASS tool: tools/oe-probe — all claims real, goal met; tree clean (git status empty), no source/test/verify.sh touched. | - `./verify.sh` → `verify: OK` exit 0; item check verbatim (`tools/oe-probe .../oe-probe-bin serve --seed 1 --port 8940 -- ok.sh && ! ... --port 8941 -- bad.sh`) → exit 0, matching NOTES/MILESTONE-MET/.git/openloop-evidence/oe-probe.txt. | - Controls: `/bin/true` as BIN → exit 1 in 0.008s with `oe-probe: /bin/true died before the port opened; log:` (fail-fast as claimed); same port 8940 probed twice back-to-back → exit 0 (port closes after SIGTERM); usage errors (missing `--`, missing/unfound ASSERTIONS.sh, missing BIN) → exit 2. | - TOOLS.md feature run for real: `--port=8944`/`--seed=1` parsed, assertion saw `OE_PROBE_URL=http://localhost:8944`, `OE_PROBE_LOG` first line `seed 1`, `OE_PROBE_PID` alive (kill -0 ok), extra args passed (`ARG1=extraArg`); bashism in assertion → `[[: not found` exit 127, proving assertions run under `sh` (dash); live serve answered real `curl $OE_PROBE_URL/api/state`. | - Minor caveat (not a reject): with the OpenLoop harness listening on default port 8080, the dead-BIN control can race into the assertion path (one run: exit 1, no message, ~5s) instead of fail-fast; documented controls with explicit ports and the rerun both behave as claimed. No TUI/input/timing changes; no GOAL/ACCEPTANCE product feature touched (dev tool only), serve/run exercised via the probe itself.

## M2 Headless world survives — green
- TDD: `cmd/openemergence/m2_metrics_test.go` (`TestRunMetricsPerDayReport`, `TestRunMetricsDeterministicFromSeed`) red first — old tree: `flag provided but not defined: -metrics` → `go test ... -run TestRunMetrics` FAIL; `sh checks/M2.sh` red first: `FAIL: run --seed 1 --ticks 10000 exited non-zero` exit 1. Implemented `sim.DayStat`/`World.DayStats` (completed days frozen at tick%144==0, partial day from live counters, food = bush berries summed, all eight action keys always present) + `cmd` `--metrics` flag and `writeMetrics`; then green.
- Evidence: `./verify.sh` → `verify: OK`; `sh checks/M2.sh` → `PASS: run: survivors 10, feed lines with reasons, state hash printed` / `PASS: metrics: per game day population, food stored, all eight action counts` / `PASS: determinism: same seed twice -> identical state hash` / `M2.sh: PASS (all checks)` exit 0; day-0 sample `{"day":0,"population":10,"food":99,"actions":{eat 33, gather 3, harvest 0, idle 26, move_to 17, plant 0, sleep 23, talk 12}}`, 3 rows for 300 ticks, sums == feed lines. CI (ci.yml) now runs `sh checks/M2.sh` — GOAL outcome 2.
- Learned: `World.feed` trims to the last 50 events, so per-day metrics must accumulate inside `Tick` (dayActions counter + dayStats rows), not be derived from the feed afterwards. ARCHITECTURE.md interface block gained `DayStats`/`DayStat` (same boundary, new method).
- [qa] QA-PASS M2 Headless world survives — all NOTES/commit claims match real output; tree clean. | - `./verify.sh` → `verify: OK` exit 0; `sh checks/M2.sh` → the three quoted PASS lines + `M2.sh: PASS (all checks)` exit 0; `go test ./cmd/openemergence -run TestRunMetrics -count=1` → both tests PASS. | - `run --seed 1 --ticks 10000 --metrics m.json` → exit 0, `survivors: 10`, `state: 2efcc81a7eb4af64` (same twice = determinism); m.json: 70 rows, day-0 row verbatim as NOTES claims (pop 10, food 99, eat 33/gather 3/harvest 0/idle 26/move_to 17/plant 0/sleep 23/talk 12), all 8 action keys + population + food in every row, action sums 14406 == 14406 feed lines; 300 ticks → 3 rows, day-0 identical. | - Red first reproduced on old tree (git archive e5ea28bf): old binary `run --metrics` → `flag provided but not defined: -metrics` exit 2; GOAL outcome 2 (`run --seed 1 --ticks 10000 --metrics`, per-day pop/food/all-eight-actions) met; CI step added to ci.yml confirmed in diff. No UI/input/timing changes; `--llm`/`--rain-at`/`--save` not delivered and not claimed — consistent with M2a-scoped increment.
- [openloop] attempt 1 on "M3a One file, one page: `web/` (index.html + app.js) embedded via `embed` and served by the" failed (its changes are saved in /home/openloop/openloop-projects/openemergence/.git/openloop-attempt-20261219-104407.940150124.patch): reviewer rejected the change: REJECT: web/vendor/pixi.min.js is a prebuilt PixiJS v8 library downloaded from the web (cdn.jsdelivr.net URL listed in REFERENCES.md) and committed to git; adding downloaded executables/libs/scripts to the repo is prohibited (also loosens TestIndexServedAtRoot's <canvas> assertion).

## M3a living world behind GET /api/state — green
- TDD: `cmd/openemergence/m3a_test.go` red first — compile (`undefined: stepWorld/newHandlerLocked`), then with stubs real wrong-value red: `tick must advance with no client action: 0 -> 0` and `GET /app.js: want 200, got 404`; green after `stepWorld` (500ms ticker = 2 ticks/s, GOAL.md L23) + `newHandlerLocked` (mu-guarded reads) + serve wiring; `-race` clean. Gap found: previous `[x]` item's commit 52e3ae0 changed only PLAN.md — `web/app.js` never existed; moved the inline script out here (my check needs `/app.js`).
- Evidence: `go test ./cmd/openemergence -run 'TestPaced|TestStepWorld|TestAppJS' -count=1` → PASS (3/3); `./verify.sh` → `verify: OK`; item check verbatim (oe-probe, port 8913) → `item check exit: 0`; live control `serve --seed 1 --port 8915`: `"tick":2` → `"tick":6` over 2s. Report: `.git/openloop-evidence/m3a-living-state.txt`. Caveat: oe-probe assertions run under plain `sh`, so the PLAN check's mid-script `[ "$a" != "$b" ]` does not gate its exit status (bad-expectation variant also exit 0) — the unit test is the real gate. CI needs no change: verify.sh's `go test ./...` runs the new test.
- [qa] QA-PASS M3a living world — all NOTES/commit/CHECKS claims match real output; tree clean; my stray serves stopped by PID. | - `./verify.sh` → `verify: OK` exit 0; `go test ./cmd/openemergence -run 'TestPaced|TestStepWorld|TestAppJS' -count=1` → 3/3 PASS, `-race` ok; red-first confirmed: old tree 52e3ae0 + m3a_test.go → `vet: undefined: stepWorld`. | - Item check verbatim (oe-probe port 8913) → exit 0; item-1 check (8903) + TestIndexServedAtRoot → exit 0; live: 3s with zero client requests tick 2→8 and 8s tick 2→18 (2 ticks/s, GOAL L23), feed fills at tick 50, villagers move/eat/talk, carry 3→1 — full JSON advances with no client action; `checks/M1.sh`/`M2.sh` → both PASS (no regression). | - Author's caveat reproduced: bad-expectation variant `[ "$a" = "$b" ]` also exits 0 (mid-script tick compare doesn't gate under plain sh) — unit tests are the real gate, as NOTES says; gap claim real (52e3ae0 touched only PLAN.md, no web/app.js). ACCEPTANCE: M1/M2 gates hold; M3 touched not met (page served: `/` 200 canvas+app.js, `/app.js` 200 polls /api/state, no `http`, no vendor; no browser on machine per DIRECTION ruling — real [ux] play is the next item). Note: villager `last[]` always empty (no sim history yet) — M4a/M4 scope, key present per item check.

## M3b Map and villagers on screen — green
- TDD: `cmd/openemergence/m3b_test.go` red first on the old tree — `bushes: want 20, got 0` and `/app.js must contain "Graphics"`; green after: `/api/state` now carries `bushes[{x,y,berries}]` (sim's `Bushes()` already existed — ARCHITECTURE.md's `web/` line updated from the retired vendored-PixiJS premise to the hand-written canvas page, and the /api/state interface line gained `bushes`, same boundary, new field so the page can draw bushes per GOAL L6) and `web/app.js` was rewritten whole: hand-written `Graphics`/`Text` helper classes, 64×64 tiles + bushes on a cached offscreen map layer, villager circles with names above lerping between polls (rAF 450ms), polling every 500ms.
- Evidence: item check verbatim (PLAN L102, port 8904) → `item check exit: 0`; first run failed because a stale `oe-m3b serve --port 8904` from the rejected 10:44 attempt (pid 3876050, exe deleted) squatted the port serving the old app.js — killed by exact PID, port refused (curl exit 7), then verbatim exit 0. `go test ./... -count=1` → all ok; `./verify.sh` → `verify: OK`; `go test ./cmd/openemergence -run 'TestM3B' -count=1` → PASS. No CI change needed: verify.sh's `go test ./...` runs the new tests.
- Learned: the sim has **no farm field** (grep: no field/plant/harvest in internal/sim) — the page's `s.field` branch is forward-compatible but draws nothing until M5; M2c's checkmark claimed a field the code never had. CHECKS.md gained the M3b bullet (unit-test command, seen red on the old tree).
