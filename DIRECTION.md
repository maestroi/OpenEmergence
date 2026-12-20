# DIRECTION — OpenEmergence goal 3, "villagers who plan their day"

**Focus:** the two fresh reds in order: CI regression — anchor the outcome-1 `-run` regex and add the outcome-3 `TestSlotsLine` gate in ci.yml, proof `/home/openloop/.local/bin/openloop ci` exits 0; then the G3M6 share leg — re-run `sh checks/G3M6.sh` clean, and if share stays <45 attack the engine's share path, never the 45/88.9 numbers. Then M8 (already green but reopened for these CI defects), release prep, M9.
**Parked:** M8/devops/M9 until CI is green; never restate the `- [!]` M1b-2 marker; no tool item (sessions drive serve via oe-probe; sleep/curl are in-check polling waits); no slow-check item — the slowest check (M6, 5m) is the one under investigation, speeding it up would hide the signal.
**Watch:** stale-FAIL-registry pattern, seventh confirmation — the M5/M6/donegate FAIL entries all have PASS evidence files; only G3M6 (43<45, 22:42) and CI (outcome-1) are fresh reds. QA reopened M8 on CI content G3M8's literal-name greps can't see — the proof is the real runner, not more greps.

**Rulings:**

- **Tags, releases and merges are human acts** and wait for this goal to be met. GOAL "Done means"
  "A release on tag `v0.3.0`: the linux x86_64 binary on GitHub Releases with the CHANGELOG section
  as notes" and ACCEPTANCE M8's release clause are rewritten to a **local proof**: the release
  workflow exists and parses, its steps are reproduced locally (tag-vs-VERSION gate, `GOOS=linux`
  build, CHANGELOG-notes extraction), a local build with the manifest's version prints it, and
  CHANGELOG has the `## 0.3.0` section (M8 bumps `VERSION` 0.2.0 → 0.3.0 and writes that section).
  No check pushes a tag, merges a PR or publishes a release. CHECKS.md holds no tag/release/merge
  gate today (goal 2's M7/M8 yardsticks already prove locally), so nothing needs retiring.
- **Goal 3's yardsticks are `checks/G3M1.sh`…`checks/G3M8.sh`** — new names, because goal 2's
  `checks/M1..M8.sh` + `checks/donegate.sh` are the ground truth goal 3 must keep passing
  (ACCEPTANCE: "goal 3 must keep passing them"). Reports go to `openloop-evidence/G3M<m>.txt` so
  goal 2's evidence is not clobbered. The `G3` prefix also keeps ci.yml's done-gate
  `! grep "checks/M"` assertion green — never write the literal `checks/M` into ci.yml.
- **CI (M8) runs literal-name go test gates** for outcomes 1, 3, 4, 6, 7, 8 (fake servers only)
  beside goal 2's verify/Terrain/SlowServer steps; Chrome-dependent yardsticks stay out of ci.yml
  (GitHub runners lack `chrome-headless-shell` — NOTES, 2026-12-19 CI fix). README/CHANGELOG/
  TRY-IT/ARCHITECTURE conformance is gated twice by design (goal 2 precedent): M8's yardstick
  checks M8's acceptance clause, release prep is the final conformance gate for every user-facing
  feature of GOAL.md.
- **The manifest of record is the root `VERSION` file** — source for `--version`, the release
  workflow and the CHANGELOG section; bumped to `0.3.0` in M8.
- **A real headless browser exists** on this box (verified above), so page milestones are proven by
  headless proxies (served assets, `/api/state`, `oe-mapshot`, playwright geometry) and the `[ux]`
  items are the real blind plays.
- **G3M5–G3M8 red is by design, not a regression** — spent: G3M5, M6, M7 and M8's yardstick all
  closed green (2026-12-20); the ladder's own work turned them green, so no fix items were added.
- **M6 replay parity is restored (2026-12-20):** the re-verify item closed 09:22 — the save doc
  gains `plans[{tick,villager,ok,goal,steps,source}]` and `replayBrain` re-runs the engine's
  plan-arrival handler (NOTES "re-verify goal-2 M6"); `M6.txt` 09:41 PASS on the clean HEAD, so
  the loop's 23:22 FAIL record and the 06:30 evidence are stale cache, not an open regression.
- **M1b-2's `- [!]` marker is stale bookkeeping:** attempt 1 timed out (01:27 blocked marker),
  attempt 2 landed the ask budget (per_day 55.4, G3M1 green 09:05, QA-PASS, M1 completed and
  archived); per the loop rules the marker stays `- [!]` — never restate it as a fix.
- **No tool item and no slow-check item this review:** the sleep/curl calls are wall-clock waits
  inherent to the share yardsticks, now scripted as bounded polling inside the check scripts
  (sessions drive serve via `tools/oe-probe`, not by hand); the M6 double-run stays — consecutive
  runs are the stability proof the share yardstick needs, and the 5-minute M6 check is the one
  under investigation, so speeding it up now would hide the signal.
- **Stale goal-2 FAIL records confirmed stale a seventh time (2026-12-20 lead run):** the
  registry's M5 (19h38m), M6 (23h21m) and done-gate (13h35m) FAIL entries all have PASS evidence
  files and predate the prior fresh re-runs — registry staleness, no fix items. The only fresh
  reds are G3M6 (`model share 43 < 45`, 22:42 — the loop's "since ede5cce" attribution is wrong,
  a NOTES-only commit) and CI (outcome-1 unanchored regex, re-run red 22:46); both are queued.
- **T1 closed and M8 stays open until `openloop ci` is green (2026-12-20 lead run):** T1's check
  re-run passes (TestLoadTestSpeeds PASS, README knobs+supply) → ticket `- [x]`. M8 was QA-reopened
  because CI's outcome-1 guard counts 11 PASS lines against `^3$` and outcome 3 has no gate —
  G3M8's literal-name greps cannot see that; the fix is the workflow (anchor + add gate, never
  weaken), and its proof is the real runner, `openloop ci` exiting 0.
