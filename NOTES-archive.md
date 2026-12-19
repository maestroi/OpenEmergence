# NOTES

## M1 Walking skeleton (2026-12-19)

- TDD: tests written first (`go test ./...` failed with `undefined: NewWorld` etc. — the only red
  possible in Go before the packages exist); then implemented, all green.
- Learned: two of my first test expectations were wrong, not the code — all 10 villagers cross
  hunger 70 on the same tick (asked 10×, not 1×), and hungry+no food+awake → idle per GOAL L29.
  Also `//go:embed web/*` keeps the `web/` prefix in the FS, so the handler serves `fs.Sub(Web, "web")`.
- Evidence — `./verify.sh` tail: `verify: OK` (gofmt, vet, build, test all pass).
- Evidence — M1 check verbatim from PLAN.md: printed `M1-CHECK-PASS`; serve log first lines:
  `seed 42` / `open http://localhost:8901`; wrong-expectation run (`grep -q "seed 43"`) exited 1.
- Next: [checks] yardstick scripts (checks/M1.sh …), then M2a `run`.
- [qa] QA-PASS M1 walking skeleton — all claims real. | - `./verify.sh` → `verify: OK`; `go test ./... -count=1 -v` → 7 tests PASS (sim: NewWorldDeterministic, TickAdvances, HungerPassing70AsksBrainOnce; llm: FallbackRules, StubIsDeterministicFromSeed; cmd: StateJSONShape, IndexServedAtRoot). | - PLAN.md M1 check verbatim (serve --seed 42 --port 8901, curl /, kill, port refuses, serve --seed 42 --port 8902) → `M1-CHECK-PASS` exit 0; log first lines `seed 42` / `open http://localhost:8901`; same seed twice identical. | - Negative control NOTES claims: `grep -q "seed 43"` on same log → exit 1, as stated. | - `serve --port 8903` (no --seed) → first line `seed 1797675474531099209` (random) then URL; `curl /` serves embedded index.html; `curl /api/state` → 10 villagers (Mira hunger 20/energy 80/health 100/carry 3/action idle), 4096 tiles — the data the page's villager-dots JS polls. | - `git status --porcelain` clean; go.mod `go 1.22`, stdlib-only. Note: page rendering is browser-side and no browser exists in this environment; M1 acceptance only requires the page served (rendering is M3), endpoint data verified above.

## [checks] yardstick (2026-12-19)

- Wrote checks/M1.sh…M8.sh (one per ACCEPTANCE milestone; report to .git/openloop-evidence/M<m>.txt,
  artifacts /tmp/opencode, M7 fake HTTP server only). No Go source changed, so no new Go test; the
  scripts' own negative control proves they can fail. Dead end: the first control sed'd flag AND
  expectation (`seed 43` everywhere) and passed — break the expectation, not the command line.
- Evidence: `for m in 1 2 3 4 5 6 7 8; do test -f checks/M$m.sh && sh -n checks/M$m.sh || exit 1; done && sh checks/M1.sh`
  → exit 0 (5 PASS lines, ends `M1.sh: PASS (all checks)`); wrong-expectation copy → exit 1
  (`FAIL: first log line is not 'seed 42'`); M2–M8 exit 1 today for missing `run`/vendor pixi/
  `/api/speed`/`--rain-at`/`--save`/`--llm`/ci.yml; `./verify.sh` → `verify: OK`.
- [qa] QA-PASS [checks] yardstick — all claims real. | - `for m in 1..8; do test -f checks/M$m.sh && sh -n checks/M$m.sh || exit 1; done && sh checks/M1.sh` → exit 0, 5 PASS lines, ends `M1.sh: PASS (all checks)` (build, conventions, serve seed+URL+page+/api/state, stop→port refuses, same-seed-twice). | - Negative control (broke only the expectation to `seed 43`, command line kept `--seed 42`) → exit 1, `FAIL: first log line is not 'seed 42'` — scripts can fail, as NOTES claims. | - M2–M8 each exit 1 today with the exact missing-feature FAILs claimed: run / web/vendor/pixi.min.js / POST /api/speed / --rain-at / --save / --llm-vs-fake-model / ci.yml; reports land in .git/openloop-evidence/M1..M8.txt per the DIRECTION ruling. | - `./verify.sh` → `verify: OK`; `git diff ab4c21fe..HEAD -- '*.go'` empty (no Go source touched, as claimed); `git status --porcelain` clean after all runs; M8's existence-only style is what the release ruling permits, M1–M7 are behavioural (real serve/curl, fake HTTP model server, metrics JSON).
- [openloop] attempt 1 on "[devops] Delivery plumbing near the start: `VERSION` file (0.1.0) as the manifest of record," failed (its changes are saved in /home/openloop/openloop-projects/openemergence/.git/openloop-attempt-20261219-102413.686183403.patch): DevOps may not change source, tests or verify.sh, but changed cmd/openemergence/main.go

## [code] Version manifest wired (2026-12-19)

- TDD: `cmd/openemergence/version_test.go` first → red on old tree
  (`VERSION manifest missing: ... no such file or directory`); then VERSION
  (0.1.0) + root `version.go` (embed; ARCHITECTURE.md updated — embed cannot
  reach above a package dir, so the manifest lives at the root) + `--version`
  case in main(). Learned from the reverted attempt: reuse its VERSION/version.go/
  case wiring, but this is a [code] item, so source+test edits are the point;
  ci/release/README/CHANGELOG stay with the next [devops] item.
- Evidence: `go test ./cmd/openemergence -run TestVersionFlagPrintsManifest -count=1 -v`
  → PASS; item check verbatim (`go build … && --version | grep -qxF "$(cat VERSION)"
  && go test ./... -count=1 && ./verify.sh`) → exit 0, `verify: OK`;
  `od -c` of `--version` → `0 . 1 . 0 \n` (byte-exact); negative control
  `grep -qxF "0.2.0"` → exit 1. CHECKS.md bullet added (seen to fail both ways).
- [qa] QA-PASS [code] version manifest — all claims real, goal met (old `--version` exited 2 "unknown command"; now prints the manifest, a real behaviour change; no input/timing/serve changes; only CLI surface touched is --version, exercised on the real binary). | - `./verify.sh` → exit 0, `verify: OK`; `go test ./cmd/openemergence -run TestVersionFlagPrintsManifest -count=1 -v` → PASS (0.43s); item check verbatim (`go build -o /tmp/opencode/oe-ver ./cmd/openemergence && --version | grep -qxF "$(cat VERSION)" && …`) → exit 0. | - `oe-ver --version | od -c` → `0 . 1 . 0 \n` byte-identical to `od -c VERSION`; negative control `grep -qxF "0.2.0"` → exit 1, as claimed; `git show 9a13ce8^:cmd/openemergence/main.go | grep -c -- '--version'` → 0 (red-on-old-tree claim consistent: no flag case, no VERSION file then). | - `oe-ver` (no args) and `oe-ver bogus` still exit 2 with usage/`unknown command` (no regression); `git status --porcelain` clean after all runs. ACCEPTANCE M1–M8: none newly met/claimed by this wiring item; it only serves M8's later "local build prints the manifest's version" devops step.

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

