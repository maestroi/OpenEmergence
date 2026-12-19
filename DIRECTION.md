# DIRECTION — OpenEmergence

**Focus:** the [ux] Model-driven play (top unchecked item): a blind tester runs the product against
a local fake OpenAI-compatible server and then a dead one — villagers act on the model's replies
with the reasons in the feed/panel, the fallback takes over, the world never stops — and reports.
The play is the check; the next command-proven milestone is M8, `sh checks/M8.sh` (red today only
on the missing Dockerfile — its ci.yml/release.yml parse and --version parts already pass).

**Parked:** M8/[devops]/M9 build work until the play closes (ladder order; the play may surface
docs gaps M8 should cover). No fix:/re-verify: items while the [ux] play is unchecked; the
[devops] weak-gate strengthening stays deferred. The M7-1219 polish gaps (tight villager click
hit-area, no rain-remaining indicator) wait for M9's play.

**Watch:** M7's rough patch closed — two failed attempts, a retracted false `[x]` claim, the
unpassable `survivors: 10` check rewritten per ruling, then a clean QA PASS; verify: OK, no area
failing repeatedly. Bookkeeping: root `./openemergence` is a stale gitignored binary (rebuild
before use) and `--help` is an unknown command — M8 docs notes.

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
- **checks/M8.sh red by design (2026-12-19):** its Dockerfile assertion fails (no Dockerfile yet);
  the ci.yml/release.yml parse and `--version` parts pass. The M8 item is the equivalent unchecked
  line, so no fix item; the [ux] play stays above it per the ladder.
- **A real headless Chromium over CDP exists (2026-12-19):** the M7-1219 play used it, so the [ux]
  testers take that real path; the headless proxies remain the milestone-check proofs (the browser
  ruling's fallback clause).
- **M7a's gate is no longer weak (2026-12-19):** M7's httptest fake-server tests are in
  internal/llm (CHECKS.md's M7a bullet says so); only [devops]'s gate stays weak and its
  strengthening stays deferred while the [ux] play is unchecked. CHECKS.md holds 24 bullets.
- **No new tool item (2026-12-19, this review):** the counted curl/sleep/./openemergence/python3/
  func runs are QA verbatim re-runs and oe-probe/oe-mapshot use, not a returning hand job; the two
  tools do the jobs (TOOLS.md) — sessions keep using them.
