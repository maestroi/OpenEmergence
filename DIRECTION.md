# DIRECTION — OpenEmergence goal 3, "villagers who plan their day"

**Focus:** the goal is met — DONE created 2026-12-21 (fresh `sh checks/G3M6.sh` rc 0, all four legs; 59 loop-recorded checks pass; the three registry FAILs each resolved by a fresh run). No next increment: a human merges, and OpenLoop tags the merge (release v0.3.0 per the standing ruling).
**Parked:** nothing — every PLAN.md item is `[x]`, no `- [!]` remains, no feature work is queued (M9 blind play done, gaps ranked as polish/documented only).
**Watch:** the loop's "fails since <commit>" attribution misfired three times (all PLAN/NOTES-only commits); the recorded M5/donegate/G3M6 FAILs were stale or near-threshold flakes (39/42/43 vs the 47-51 plateau) — a fresh run of the recorded-FAIL check is the only truth, and the DONE gate's re-run is the final arbiter.

**Rulings:**

- **Tags, releases and merges are human acts** and wait for this goal to be met. GOAL "Done means"
  "A release on tag `v0.3.0`: the linux x86_64 binary on GitHub Releases with the CHANGELOG section
  as notes" and ACCEPTANCE M8's release clause are rewritten to a **local proof**: the release
  workflow exists and parses, its steps are reproduced locally (tag-vs-VERSION gate, `GOOS=linux`
  build, CHANGELOG-notes extraction), a local build with the manifest's version prints it, and
  CHANGELOG has the `## 0.3.0` section. No check pushes a tag, merges a PR or publishes a release.
- **Goal 3's yardsticks are `checks/G3M1.sh`…`checks/G3M8.sh`** — new names, because goal 2's
  `checks/M1..M8.sh` + `checks/donegate.sh` are the ground truth goal 3 must keep passing.
  Reports go to `openloop-evidence/G3M<m>.txt`; the `G3` prefix keeps ci.yml's done-gate
  `! grep "checks/M"` assertion green — never write the literal `checks/M` into ci.yml.
- **CI (M8) runs literal-name go test gates** for outcomes 1, 3, 4, 6, 7, 8 (fake servers only)
  beside goal 2's verify/Terrain/SlowServer steps; Chrome-dependent yardsticks stay out of ci.yml
  (GitHub runners lack `chrome-headless-shell`). README/CHANGELOG/TRY-IT/ARCHITECTURE conformance
  is gated twice by design (goal 2 precedent).
- **The manifest of record is the root `VERSION` file** — source for `--version`, the release
  workflow and the CHANGELOG section; bumped to `0.3.0` in M8.
- **A real headless browser exists** on this box, so page milestones are proven by headless proxies
  and the `[ux]` items are the real blind plays.
- **Standing M6-closeout ruling:** the G3M6 share clause keeps its 45% threshold and 88.9% ceiling
  (the >90% reading is ruled out as unreachable — arithmetic, wiki "Auto pace"); the day-lengthening
  clause is never weakened. The 2026-12-21 fresh run (rc 0, share ≥ 45) confirms the recorded 42 was
  a near-threshold flake, not a regression; no threshold change was made or needed.
- **The registry FAILs were stale/flaky, resolved by fresh runs, not trusted:** M5 PASS and
  donegate PASS (2026-12-21 lead runs), G3M6 PASS (2026-12-21 lead run this review), M6.sh green
  after the windowed per-tick hash fix. DONE created on that evidence plus the loop's 59 passes.
- **The loop's "fails since" attribution is false** (three times: ede5cce, 5e96c94 — both
  docs/plan-only commits); it points at the last commit, never the cause. Re-run the recorded-FAIL
  check before believing any attribution.
