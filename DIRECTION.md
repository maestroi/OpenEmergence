# DIRECTION — OpenEmergence goal 3, "villagers who plan their day"

**Focus:** the new re-verify item above M4b-1 — `sh checks/M6.sh` back to green (goal-2 replay yardstick, red since 06:30 on the committed tree: serve-save replay exits non-zero after the plan-save changes); then M4b-1 via `go test ./internal/sim -run TestFinishedPlanAsksModel -count=1 -v | grep -q '^--- PASS'`.
**Parked:** M4b-2/M4c, M5–M9 and every `[ux]` until M6 is green — goal-2 yardsticks are goal 3's floor (ACCEPTANCE), and M7's autosave/resume/replay builds on the same parity machinery.
**Watch:** the loop cache lags the tree both ways — recorded M5 FAIL (03:04) is stale (M5.txt re-passed 04:01 after the plan-priority/no-pileup fix), while M6's recorded FAIL was stale last night but is real now (evidence 06:30) — compare evidence mtimes before ruling; two M4b attempts were rejected (deleted MILESTONE-MET; nil `v.plan.Source` after clearing a finished plan — patch saved at `.git/openloop-attempt-20261220-084407.357009517.patch`); the never-run `plan ...` gate entries stay with the DONE gate.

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
- **M1b attacks the ask budget, not the plan loop, and keeps replay parity:** wiki [[Stub day
  plans]] ruled out by measurement exhaustion→continue, gather×3 on the hungry walk, arrival
  re-plan alone, and StockCap=5 stocking — M1b works the ask rules (6-tick spacing, meeting/need
  asks) and routine eating/sleeping; a finished plan must still RETURN out of askMany or replay
  breaks (`tick N differs`).
- **M5's recorded FAIL (2026-12-20 03:04) is stale:** evidence `M5.txt` re-passed 04:01 after the
  plan-priority/no-pileup fix (CHECKS.md "M2a plan priority + no-pileup unit gate", green) — no
  fix item; the loop cache lags the tree (the Watch pattern, second occurrence).
- **M6's FAIL is real (2026-12-20 lead):** evidence `M6.txt` 06:30 "FAIL: replay of the serve save
  exited non-zero" on the committed tree (no code commit since; M6 passed 01:58:50 before the
  M2a/M2/M3/M4a plan-save changes) — last night's "M6 is stale" ruling does not apply to this
  record. Goal-2 ground truth outranks feature work, so the `- [ ] re-verify: goal-2 M6 Exact
  replay preserved ...` item sits above M4b-1; the matching 23:21 loop record is corroboration,
  not staleness, this time.
- **M4b-1 stands after the two reviewer rejections:** the nil-pointer diagnosis is real (`engine.go`
  must not read `v.plan.Source` after clearing a finished plan; the failed attempt's test only used
  a fake whose plans are invalid, so verify.sh missed it), the patch is preserved at
  `.git/openloop-attempt-20261220-084407.357009517.patch`, and the re-added M4b-1 item (with its
  valid-plans test) is the top feature work after the M6 re-verify.
