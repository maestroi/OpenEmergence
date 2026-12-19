# DIRECTION — OpenEmergence

**Focus:** nothing left to build — the goal is met and `DONE` holds the evidence
(`./verify.sh` → `verify: OK`; 25 loop-recorded checks green; GOAL outcomes 1–5 and
done-means all proven). If the loop ever reopens the plan, the first due work is the
[devops] weak-gate strengthening (docs-coverage assertion beside `sh checks/M8.sh`).

**Parked:** the M9 play's four ranked polish gaps (spawn name-label overlap, checkerboard
empty-bar cells, dead margins at 1280×800, `--help` exiting 2 instead of printing usage):
polish, not GOAL criteria, no fix item filed — do not start them unless a person asks.
Tagging `v0.1.0` and publishing the release stay human acts (tag suggested in NOTES.md).

**Watch:** no area failing repeatedly: verify OK, all 25 recorded checks green, two
QA-PASS plays (one over real headless Chromium via CDP). Bookkeeping: root
`./openemergence` is a stale gitignored binary (rebuild before use); port 8080 is the
OpenLoop harness (use 8901+).

**Rulings:**

- **Tags, releases, merges are human acts** and wait for this goal to be met. Every such ask is
  rewritten to a local proof: the release workflow exists and parses, a local build prints the
  manifest's version, the CHANGELOG has the section. No check pushes a tag, merges a PR or publishes
  a release. ACCEPTANCE M8 already says "checked locally only (no push)"; CHECKS.md exists and holds
  no tag/release/merge check, so there is nothing to retire.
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
- **No new tool item (2026-12-19 review):** the counted `tools/oe-probe` 23 calls/3 sessions are the
  tool in use, not the hand serve+sleep+curl job returning, and the 6 `!` calls are negative
  controls inside checks; oe-probe already does the job (TOOLS.md), so sessions keep using it.
  Same holds this review: the counted oe-m3b/curl/python3 runs are the archived M3b item check's
  own hand-rolled machinery and QA verbatim re-runs, not new hand work.
- **Weak checks judged, strengthening deferred (2026-12-19 review 2):** M7a's check
  `go test ./internal/llm -count=1` and [devops]'s `grep -q "^## $(cat VERSION)" CHANGELOG.md`
  both pass today *before* their milestones (internal/llm's only tests are the stub/night ones;
  CHANGELOG already carries `## 0.1.0`) — weak; noted as two new CHECKS.md bullets. Their
  strengthening `- [ ] fix:` items are deferred: none may be added while the two unchecked `[ux]`
  plays exist — finish those first. (The earlier "no weak-check strengthening needed" ruling is
  superseded by this one.)
- **A real headless Chromium over CDP exists (2026-12-19):** the M7-1219 play used it, so the [ux]
  testers take that real path; the headless proxies remain the milestone-check proofs (the browser
  ruling's fallback clause).
- **M7a's gate is no longer weak (2026-12-19):** M7's httptest fake-server tests are in
  internal/llm (CHECKS.md's M7a bullet says so); only [devops]'s gate stays weak and its
  strengthening stays deferred while the [ux] play is unchecked. CHECKS.md holds 24 bullets.
- **No new tool item (2026-12-19, this review):** the counted curl/sleep/./openemergence/python3/
  func runs are QA verbatim re-runs and oe-probe/oe-mapshot use, not a returning hand job; the two
  tools do the jobs (TOOLS.md) — sessions keep using them.
- **Goal met — DONE created (2026-12-19, this review):** `./verify.sh` → `verify: OK` re-run,
  all 25 recorded checks green, GOAL outcomes 1–5 + done-means proven (outcome 5 per GOAL L19 is
  the httptest fake-server tests, which pass). The [devops] weak CHANGELOG-grep stays flagged in
  CHECKS.md; its milestone is also covered by the stronger M8 yardstick and QA-verified docs, so
  no strengthening increment is due — first candidate if the plan reopens. The "M8 red by design"
  ruling is dropped: M8 closed green. M9's four ranked gaps are polish, not GOAL criteria.
