# DIRECTION — OpenEmergence

**Focus:** M6 Saves replay exactly (next unchecked item): `openemergence replay FILE` re-applies the
save's recorded decisions and god actions from the seed, printing `state: <hex>` + `replay ok`
(exit 0) — and `tick N differs` (exit 1) for a differing save; proof: `sh checks/M6.sh`. Per
wiki/Save and load the document already holds everything (decisions + god with tick, rng = seed):
M6 adds only the replayer and the diff report, and must tolerate `god: null` (QA note).

**Parked:** M7a/M7 model work (fake HTTP only), M8/[devops]/M9 local proofs, and the [ux] plays
stay where the ladder puts them; no new fix:/re-verify:/[ux] items while the two unchecked `[ux]`
plays exist, and the M7a/[devops] weak-gate strengthening stays deferred per the ruling below.

**Watch:** steady green — M5b and M5 closed with QA passes; verify.sh and the M2–M5 yardsticks
recorded OK; no area failing repeatedly. Bookkeeping for M8: the root `./openemergence` is a stale
gitignored binary and `--help` is an unknown command — a docs note there.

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
- **No plan edit this review (2026-12-19 review 4):** all 21 recorded checks pass (verify.sh and
  the M2–M5 yardsticks recorded OK at the tail); nothing fails, blocks, or contradicts a `- [x]`,
  and the ladder's dependency order holds. `replay` stays M6's milestone (wiring rulings above);
  no tool item — the counted curl/python3/sleep runs are the closed M5a/M5b item checks' own
  machinery and QA verbatim re-runs, tar = git-archive negative controls, and oe-probe/oe-mapshot/
  checks/M*.sh do the jobs; no fix/re-verify/[ux] additions — the two unchecked `[ux]` plays gate
  them. CHECKS.md now holds 21 bullets (the review-2 count is stale), all milestone-tagged, none
  asking for a tag/release/merge; the weak M7a/[devops] gates stay noted with strengthening
  deferred.
