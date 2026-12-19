# DIRECTION — OpenEmergence goal 3, "villagers who plan their day"

**Focus:** the headless stub village completes M1 — `sh checks/G3M1.sh` green (seed-1 10000 ticks,
all 10 alive, asks ≤80/day, routine marks) — starting with the queued CI regression (gofmt
`internal/sim/sim.go`; check `/home/openloop/.local/bin/openloop ci`), then M1b-1 (routine + engine
rebuild from the handoff), M1b-2 (ask budget), M1 (gather-failure, carry 0, is the known blocker).

**Parked:** browser and model-server work (M2a/M2, M3–M9) and every `[ux]` play stay parked until
`sh checks/G3M1.sh` is green — M1 is headless and the ask budget/survival are still open.

**Watch:** the single M1b item died on 3 context compactions; the split plus M1b-1's scope guard
keep rungs small — lean on the handoff and the wiki's ruled-out list, never re-explore a ruled-out
approach. CI's red rode in on a commit after a green QA — re-run `./verify.sh` before claiming any
source commit green.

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
- **Recorded results stand; nothing was re-run (2026-12-19 lead):** the loop recorded 46 checks
  green and the session recorded verbatim rc-0 item checks for the three goal-3 `[x]` items
  ([devops] plumbing, [checks] yardsticks, M1a skeleton — NOTES.md); no check fails, so PLAN.md is
  unchanged this run and the never-run item checks are left to the DONE gate, which re-runs them.
- **G3M1–G3M8 red is by design, not a regression:** each yardstick gates a future milestone and
  was seen red on the pre-goal-3 tree for its missing feature (CHECKS.md, NOTES 2026-12-19); no
  `fix:` item is added for them — the ladder's own work greens them (M1b/M1 green G3M1, and so on).
- **M1b attacks the ask budget, not the plan loop, and keeps replay parity:** wiki [[Stub day
  plans]] ruled out by measurement exhaustion→continue, gather×3 on the hungry walk, arrival
  re-plan alone, and StockCap=5 stocking — M1b works the ask rules (6-tick spacing, meeting/need
  asks) and routine eating/sleeping; a finished plan must still RETURN out of askMany or replay
  breaks (`tick N differs`).
- **CI red (run 50550064785) is a one-line gofmt failure** — `.git/openloop-ci-failed.log`:
  `verify: these files need gofmt: internal/sim/sim.go`; the queued `regression [ci]` item at the
  top of the ladder fixes it without weakening the workflow (check: `openloop ci`). The dropped
  M1b attempt's measurements stand (NOTES handoff): seed-1 @1440 gives asks 34.3/day ≤80 and
  routine 325 but only 7/10 alive — gathering fails (51 attempts, carry stays 0, bush berries
  ~85–100), not supply; M1b-1/M1b-2 redo the proven engine+routine+ask work from the last green
  commit, the gather-failure fix rides M1's yardstick (G3M1: 10/10 @10000), and the ruled-out list
  above is not re-explored.
