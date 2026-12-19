# DIRECTION — OpenEmergence

**Focus:** M3a→M3b→M3 — the MVP: one binary serves the embedded PixiJS page (web/vendor + licence,
`/api/state`) and draws map + villagers; the milestone proof is `sh checks/M3.sh`.

**Parked:** M4+ panel details, M5/M6 save-replay, M7 model work, M8 docs/CI/release prep — behind the
MVP. No real model ever (fake HTTP only); no tag/release/merge asks — local proofs only (Rulings).

**Watch:** no failure pattern — `verify: OK`, six recorded checks green, M2 ladder closed. oe-probe is
in use (23 calls/3 sessions): keep driving serves with it; grep-only checks never prove "renders".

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
- **No new tool item (2026-12-19 review):** the counted `tools/oe-probe` 23 calls/3 sessions are the
  tool in use, not the hand serve+sleep+curl job returning, and the 6 `!` calls are negative
  controls inside checks; oe-probe already does the job (TOOLS.md), so sessions keep using it.
- **PLAN.md untouched (2026-12-19 review):** `verify: OK` plus the six recorded checks pass, no
  failing check, no wiring gap (only `replay` remains, = M6), no duplicates, dependency order holds —
  the next unchecked item M3a stands as the focus.
