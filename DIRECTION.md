# DIRECTION — OpenEmergence goal 3, "villagers who plan their day"

**Focus:** M2a — plans reach the page (`/api/state` `plan:{goal,steps,current}`, morning `Mira plans: … (model)` feed line, `(routine)` marks, selected-panel plan with its current step, stub model panel) via `go test ./cmd/openemergence -run TestPlanSurface -count=1 -v | grep -q '^--- PASS'`; then M2 closes the MVP via `sh checks/G3M2.sh`.
**Parked:** M3–M8 model-server/auto-speed/survival/autosave/docs work, M8a name overlap and every `[ux]` play until `sh checks/G3M2.sh` is green.
**Watch:** keep rungs small (M1b-2 died twice on compactions holding the whole ask budget; the M1a/M1b-1 split landed); the loop cache lags the tree — recorded `checks/M6.sh` FAIL is stale (`M6.txt` re-passed 01:58:50), so check evidence mtimes before queuing a fix; lean on wiki [[Stub day plans]].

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
- **M1 is the walking skeleton, M2 the MVP** — ACCEPTANCE's first two milestones, delivered in
  order, no pre-work. The first `[ux]` follows M2 because M1 is headless-only.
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
- **G3M1–G3M8 red is by design, not a regression:** each yardstick gates a future milestone and
  was seen red on the pre-goal-3 tree for its missing feature (CHECKS.md, NOTES 2026-12-19); no
  `fix:` item is added for them — the ladder's own work greens them (M1b/M1 green G3M1, and so on).
- **M1b attacks the ask budget, not the plan loop, and keeps replay parity:** wiki [[Stub day
  plans]] ruled out by measurement exhaustion→continue, gather×3 on the hungry walk, arrival
  re-plan alone, and StockCap=5 stocking — M1b works the ask rules (6-tick spacing, meeting/need
  asks) and routine eating/sleeping; a finished plan must still RETURN out of askMany or replay
  breaks (`tick N differs`).
- **No new item from the recorded results (2026-12-19 lead):** the loop's `M6 yardstick script`
  FAIL ("replay of the serve save exited non-zero", 14m ago) is the M1b-1 guard run *before* the
  replay-parity fix 975edf8 — `sh checks/M6.sh` re-run once on the committed tree → "M6.sh: PASS
  (all checks)" rc 0 (evidence `.git/openloop-evidence/M6.txt`, 23:33) — so no fix item, and the
  never-run item checks ([devops] plumbing, [checks] yardsticks, M1a) stay with the DONE gate as
  ruled before (M1b-1's check was loop-run green 23:35). No `tool:` item: the hand-run counts
  (jq/func/oe-g3) are ordinary metrics inspection and the program itself; the yardsticks and the
  item checks' embedded jq/oe-probe already do those jobs.
- **M1 is closed green (2026-12-20):** `sh checks/G3M1.sh` PASS — asks `per_day` 55.4 ≤ 80,
  classes plan_step 612 + routine 599 > decision 320, survivors 10/10 at 10000 ticks,
  TestPlanSteps/TestAskRules/TestRoutineRules PASS — and goal 2's M1–M8 + donegate stay green;
  the next increments are M2a then M2 (`sh checks/G3M2.sh`), not the parked M3–M9.
