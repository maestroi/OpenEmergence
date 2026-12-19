# DIRECTION — OpenEmergence

**Focus:** the `tools/oe-probe` serve-probe helper, proven by its check (positive probe against the
real `serve` passes, wrong-seed control fails); then the M2b Needs ladder
(`go test ./internal/sim -run Needs -count=1 && oe run --seed 1 --ticks 3000 | grep -q "^survivors: 10$"`),
then M2c/M2 — the engine ladder the MVP (M3) depends on.

**Parked:** M4+ page details, M7 model work, M8 docs/CI polish and release prep — they sit behind
the MVP (M3: map and villagers render, a person can use it) and the M2 engine ladder that MVP
depends on (a page with dead villagers is not the MVP). No real model is ever used; fake HTTP
servers only. No tag/release/merge asks — local proofs only (see Rulings).

**Watch:** no failure pattern — `verify: OK`, the four recorded checks green, M2a QA-passed. The
serve+sleep+curl+parse job was hand-run across 5 sessions (the tool item attacks it); keep the
standing rule that a grep-only check never passes for "renders" — the `[ux]` plays are the render
proof.

**Rulings:**

- **Tags, releases, merges are human acts** and wait for this goal to be met. Every such ask is
  rewritten to a local proof: the release workflow exists and parses, a local build prints the
  manifest's version, the CHANGELOG has the section. No check pushes a tag, merges a PR or publishes
  a release. ACCEPTANCE M8 already says "checked locally only (no push)"; CHECKS.md does not exist
  yet, so there is no old check to retire.
- **"The manifest's version" is the root `VERSION` file** (0.1.0), the single source for
  `--version`, the release workflow, the Dockerfile and the CHANGELOG section.
- **No GUI/headless browser exists on this machine.** Page milestones are proven by headless proxies
  (served assets, state API, tick pacing, control endpoints); the `[ux]` items after them are the
  real play: the tester uses the closest real-user path available (a real browser if one ever
  exists, otherwise driving the page exactly as a browser would — every asset it loads, its polling
  and controls — against the live server) and reports.
- **No separate wiring increment added (2026-12-19):** the CLI wires `serve` end to end and the only
  unwired GOAL entry point, headless `run`, is exactly what unchecked item M2a builds and wires
  (file `cmd/openemergence`, command named in its check); a top wiring item would duplicate M2a.
- **`[checks]` item strengthened in place, not by a new item (2026-12-19):** its old check proved
  only existence + `sh -n`; it now also requires `sh checks/M1.sh` to pass against the green M1
  build (known-good reference). A separate strengthening item would duplicate the same work.
- **Evidence naming (2026-12-19):** M1 produced only /tmp logs whose verbatim result lives in
  MILESTONE-MET/NOTES, so no rename increment was added (it would be a second fix-kind item while
  unchecked `[ux]` items exist); instead the `[checks]` item now requires each script's report at
  `.git/openloop-evidence/M<m>.txt` per LESSONS.md.
- **One tool item, the serve probe (2026-12-19):** the loop-counted hand runs (curl 11/3 sessions,
  sleep 8/5, python3 import 10/4) are all the same start-serve–wait–curl–parse job, and the next
  five item checks plus the `[ux]` plays need it again; `openloop play` drives terminal UIs only,
  so one `tools/oe-probe` item sits directly above M2b. No other tool item this run.
- **No wiring increment this run either (2026-12-19):** `serve` and `run` are wired and QA-verified
  end to end; the only remaining unwired GOAL entry point, `replay`, is milestone M6 itself, so a
  top wiring item would duplicate it (extends the wiring ruling above).
- **No weak-check strengthening needed (2026-12-19):** all eight `checks/M*.sh` assert behaviour
  (exact seed lines, pacing ranges, determinism, rain-vs-dry harvest comparison, tamper detection),
  not existence; the grep-only item checks (M3a/M3b/M4a) are mid-ladder proxies whose milestone is
  covered by its yardstick plus the `[ux]` play per the browser ruling — no strengthening item added.
