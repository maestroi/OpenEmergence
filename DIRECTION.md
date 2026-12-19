# DIRECTION — OpenEmergence

**Focus:** the `[ux]` First real play (next unchecked item): a blind tester drives the served page
(seed 1, a full game day, Pause/Play + speed) exactly as a browser would and reports what feels
wrong — the play is the check. Then M4a; M4 closes with `sh checks/M4.sh`.

**Parked:** M5+ (rain/save), M6 replay, M7 model (fake HTTP only), M8/[devops]/M9 (local proofs
only, no tag/merge). No new tool items — oe-probe/oe-mapshot do the job.

**Watch:** all recorded checks green (11/11 + verify.sh OK). The cycle's one reopen (M3b: drawMap
defined but never called) was caught by oe-mapshot's pixel census, not the grep-only item check —
render claims stay on oe-mapshot. wiki/Checks yardstick.md's "M2–M8 exit 1 today" is stale for
M2/M3 (their yardsticks pass now); CHECKS.md supersedes.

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
  Extended the same day: `serve` and `run` are wired and QA-verified end to end; the only remaining
  unwired GOAL entry point, `replay`, is milestone M6 itself, so a top wiring item would duplicate
  it. Still holds this review: verify.sh → `verify: OK`, the program runs end to end on real inputs.
- **Evidence naming (2026-12-19):** M1 produced only /tmp logs whose verbatim result lives in
  MILESTONE-MET/NOTES, so no rename increment was added (it would be a second fix-kind item while
  unchecked `[ux]` items exist); instead the `[checks]` item now requires each script's report at
  `.git/openloop-evidence/M<m>.txt` per LESSONS.md.
- **One tool item, the serve probe (2026-12-19):** the loop-counted hand runs (curl 11/3 sessions,
  sleep 8/5, python3 import 10/4) are all the same start-serve–wait–curl–parse job, and the next
  five item checks plus the `[ux]` plays need it again; `openloop play` drives terminal UIs only,
  so one `tools/oe-probe` item sits directly above M2b. No other tool item this run.
- **No weak-check strengthening needed (2026-12-19):** all eight `checks/M*.sh` assert behaviour
  (exact seed lines, pacing ranges, determinism, rain-vs-dry harvest comparison, tamper detection),
  not existence; the grep-only item checks (M3a/M3b/M4a) are mid-ladder proxies whose milestone is
  covered by its yardstick plus the `[ux]` play per the browser ruling — no strengthening item added.
- **No new tool item (2026-12-19 review):** the counted `tools/oe-probe` 23 calls/3 sessions are the
  tool in use, not the hand serve+sleep+curl job returning, and the 6 `!` calls are negative
  controls inside checks; oe-probe already does the job (TOOLS.md), so sessions keep using it.
  Same holds this review: the counted oe-m3b/curl/python3 runs are the archived M3b item check's
  own hand-rolled machinery and QA verbatim re-runs, not new hand work.
- **`checks/M3.sh` vendor assertions retired (2026-12-19 review):** they demand
  `web/vendor/pixi.min.js` + `web/vendor/LICENSE`, which the no-downloaded-library ruling forbids
  committing, so M3's check could never pass as written; GOAL.md L51's vendoring is overridden for
  the yardstick too — delivering M3 rewrites those two assertions to the hand-written-canvas
  premise and keeps the rest.
- **`checks/M3.sh`'s `grep -q PIXI` retired with them (2026-12-19 review):** `web/app.js` has zero
  `PIXI` occurrences (hand-written `Graphics`/`Text` helpers per the no-downloaded-library ruling),
  so that assertion could never pass either; M3's delivery rewrites it to the page premise and the
  `Graphics`/`Text`/`api/state` asserts stay as its proof. Recorded in the M3 item's ruling text.
