# DIRECTION — OpenEmergence goal 3, "villagers who plan their day"

**Focus:** M1b-2 — the ask budget: gate every ask by the GOAL rules (06:00/waking plan, failed-step/
finished-plan/meeting/need decisions, 6-tick spacing) so seed-1 @1440 asks ≤80/day (now 132.2) with
replay parity intact; then M1 closes the skeleton with `sh checks/G3M1.sh` (≤80/day, 10/10 @10000,
plan+routine majority, TestAskRules/TestRoutineRules green).

**Parked:** browser and model-server work (M2a/M2, M3–M9) and every `[ux]` play until
`sh checks/G3M1.sh` is green — M1 is headless and the ask budget is still open.

**Watch:** the single M1b item died on 3 context compactions; the split rungs landed green — keep
rungs small and lean on the wiki's ruled-out list ([[Stub day plans]]), never re-explore. The loop's
check cache can lag the tree (M6): compare a recorded failure's time against the fix commit and
evidence mtimes before queuing a fix; re-run `./verify.sh` before claiming a source commit green.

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
- **Gather-failure is not M1's blocker on the current tree:** it belonged to the dropped attempt's
  excluded full engine rebuild (M4 7/10 there); M1b-1's minimal layer keeps goal-2 M4 10/10 @10000
  green, so M1's open gap is the ask budget (per_day 132.2 → ≤80), rung M1b-2 then
  `sh checks/G3M1.sh`.
