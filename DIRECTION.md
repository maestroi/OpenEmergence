# DIRECTION — OpenEmergence

**Focus:** M5a Rain (next unchecked item): farm field + rain in `internal/sim` (wiki/Map render:
no field exists yet), `--rain-at`/`/api/rain`/Rain button, crops 144 vs 288 ticks — the item's
check proves it; then M5b save/load; M5 closes with `sh checks/M5.sh`.

**Parked:** M6 replay, M7 model (fake HTTP only), M8/[devops]/M9 (local proofs, no tag/merge).
No new tool items (oe-probe/oe-mapshot do the jobs) and no new fix:/re-verify:/[ux] items while
the two unchecked `[ux]` plays exist.

**Watch:** 15 recorded checks + verify.sh green; the cycle's one reopen (M3b drawMap never called)
stays caught by oe-mapshot — render claims stay there. New: two plan checks pass before their
milestones (M7a's go test, [devops]'s CHANGELOG grep) — weak, noted in CHECKS.md, strengthening
deferred per the one-fix rule.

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
- **Wiring, extended (2026-12-19 review 2):** `--load` (M5b), `--rain-at` (M5a) and `--llm http`
  (M7a) are likewise unchecked milestones themselves; a top wiring item would duplicate them, so
  none added (same ruling as the replay one above).
- **CHECKS.md exists now (2026-12-19 review 2):** the tags ruling's "CHECKS.md does not exist yet"
  tail is moot — it holds 17 bullets and none asks for a tag/release/merge, so there is still
  nothing to retire.
- **M5a builds the farm field (2026-12-19 review 2):** wiki/Map render verified the sim has no
  field/plant/harvest today, and M5's rain-vs-dry comparison needs it — M5a's item text already
  says "field crops ripen", so no plan edit; sessions read wiki/Map render before starting M5a.
