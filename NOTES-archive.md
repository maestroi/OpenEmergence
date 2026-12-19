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

