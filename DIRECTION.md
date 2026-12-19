# DIRECTION — OpenEmergence

**Focus:** M5b Save and load (next unchecked item): Save button + `POST /api/save`,
`serve --load FILE` continuing the saved world, `run --save FILE` — the item's own check
proves it (serve → save → file with seed/tick → `--load` continues). Then M5 closes with
`sh checks/M5.sh`: its remaining red is outcome 3 — the stub must plant/harvest so the
`--rain-at 0` run harvests more than the dry run (wiki/Rain and field: engine actions and
the 16-tile field are ready, the stub never plants yet); M5's item text already says this,
so no plan edit.

**Parked:** M6 replay, M7 model (fake HTTP only), M8/[devops]/M9 (local proofs, no tag/merge).
No new tool items (oe-probe/oe-mapshot do the jobs) and no new fix:/re-verify:/[ux] items while
the two unchecked `[ux]` plays exist — the weak M7a/[devops] gates stay deferred per the ruling
below.

**Watch:** steady green cycle — fix spawn-sleep, M4a, M4, M5a all green with QA passes;
verify.sh re-run once this review → `verify: OK`; M2/M3/M4 yardsticks re-pass after M5a's
field carve. No area failing repeatedly. Bookkeeping only: root `./openemergence` is a stale
pre-M5a binary (gitignored; every check builds its own) and `--help` is an unknown command —
a docs note for M8.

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
- **No plan edit this review (2026-12-19 review 3):** all 18 recorded checks pass and verify.sh was
  re-run once → `verify: OK`; no failing or blocked item, ladder dependency order holds, and the
  never-run plan checks (M2b/M2c/M3a archived, fix-sleep/M4a green, M5a's item check recorded in
  MILESTONE-MET with QA verbatim exit 0) need no re-run. M5a is `- [x]` (loop archive a74c8b1);
  next unchecked item is M5b.
- **M5's remaining work is the stub's plant/harvest (2026-12-19 review 3):** wiki/Rain and field
  verified the sim's plant/harvest actions and field are ready and the stub never plants — that
  wiring is what makes checks/M5.sh's outcome-3 comparison (`--rain-at 0` harvests > dry)
  possible; M5's item text and check already name it, so no plan edit, and M5b stays above it
  because M5's item includes the Save/--load round trip.
