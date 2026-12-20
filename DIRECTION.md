# DIRECTION — OpenEmergence goal 3, "villagers who plan their day"

**Focus:** M4c — `sh checks/G3M4.sh` green (completes ACCEPTANCE M4): the fast-fake share half is already fixed by M4b-2 (evidence 06:49 predates it; TestFastFakeShare green 09:43); what remains is the 5 s slow-fake half — model share drops vs the fast run, fallback share rises, timed-out asks marked `(fallback: timeout)` — and the 390×844 gate (wiki [[Model panel]]).
**Parked:** M5–M9, both `[ux]` plays and M8a until M4c closes (G3M5–G3M8 red by design); the `- [!]` M1b-2 marker is stale bookkeeping (work landed, QA-passed, G3M1 green, M1 archived) — never restate it; next unchecked item is M4c.
**Watch:** loop cache lags the tree — third straight stale FAIL record (M5 03:04, M6 23:22, done-gate 09:08 vs evidence PASS 04:01 / 09:41 / 09:37 on clean HEAD); compare evidence mtimes against the record before ruling; never-run `plan ...` gate entries stay with the DONE gate.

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
- **G3M4–G3M8 red is by design, not a regression:** each yardstick gates a future milestone
  (G3M4 share gate = M4b-2/M4c, G3M5–G3M8 = the missing-test gates of M5/M6a/M7a/M8, seen red on
  the pre-goal-3 tree); no `fix:` item is added for them — the ladder's own work greens them.
- **M5's recorded FAIL (2026-12-20 03:04) is stale:** evidence `M5.txt` re-passed 04:01 after the
  plan-priority/no-pileup fix (CHECKS.md "M2a plan priority + no-pileup unit gate", green) — no
  fix item; the loop cache lags the tree (the Watch pattern, second occurrence).
- **M6 replay parity is restored (2026-12-20):** the re-verify item closed 09:22 — the save doc
  gains `plans[{tick,villager,ok,goal,steps,source}]` and `replayBrain` re-runs the engine's
  plan-arrival handler (NOTES "re-verify goal-2 M6"); `M6.txt` 09:41 PASS on the clean HEAD, so
  the loop's 23:22 FAIL record and the 06:30 evidence are stale cache, not an open regression.
- **The done-gate 09:08 FAIL record is stale:** that failure was the dirty tree (untracked
  `internal/sim/m4b_finished_test.go` left by the rejected M4b attempt, committed as d7dc480 →
  red test), fixed by 8ac63ae's model-first cadence (NOTES "[guard resolved]"); `donegate.txt`
  09:37 PASS on clean HEAD 7c31e8f — no fix item (the Watch pattern, third occurrence).
- **M1b-2's `- [!]` marker is stale bookkeeping:** attempt 1 timed out (01:27 blocked marker),
  attempt 2 landed the ask budget (per_day 55.4, G3M1 green 09:05, QA-PASS, M1 completed and
  archived); per the loop rules the marker stays `- [!]` — never restate it as a fix, and the
  ladder's next unchecked work is M4c.
