# DIRECTION — OpenEmergence goal 3, "villagers who plan their day"

**Focus:** the one open item — the G3M6 share clause: fresh readings 42 (00:53) and 43 (22:42) < 45 against the 47-51 plateau while the day-lengthening clause holds and a PASS is recorded at 58dace8 between them; the loop's "since 5e96c94" attribution is false (PLAN-only commit; the only code in the window is the save/replay-hashes tamper fix 6d0ac19, no share code). Confirm flake-vs-shift with clean low-load re-runs, then attack the engine's share path or the check's best-sample window; proof `sh checks/G3M6.sh` exits 0. Then re-run the DONE gate's set and create DONE with fresh evidence.
**Parked:** the DONE file until G3M6 passes (GOAL outcome 7 rides on it); no slow-check item — G3M6.sh (5m) is the check under investigation, speeding it up would hide the signal; no new fix/re-verify/[ux] items while the regression item is open; every other milestone is [x] and the M9 play is done — no feature work to start.
**Watch:** loop attribution misfired a third time (ede5cce NOTES-only, 5e96c94 PLAN-only) — "fails since <commit>" points at the last commit, never the cause; a fresh run of the recorded-FAIL check is the only truth. Registry FAILs M5/donegate/M6(goal-2) are all stale (fresh PASSes; the tamper red is fixed, M6.sh green). G3M6's share clause hovers under its threshold (39/42/43 vs 47-51 plateau) — attack the cause, not the threshold.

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
- **No tool item and no slow-check item this review:** the sleep/curl calls are wall-clock waits
  inherent to the share yardsticks, now scripted as bounded polling inside the check scripts
  (sessions drive serve via `tools/oe-probe`, not by hand); the M6 double-run stays — consecutive
  runs are the stability proof the share yardstick needs, and the 5-minute M6 check is the one
  under investigation, so speeding it up now would hide the signal.
- **M6 tamper red is fresh, not stale (2026-12-21 lead run):** fresh runs of the three registry
  FAILs — M5 PASS (after killing stale QA serves on ports 8974/8978 by exact PID), donegate PASS
  (stale-registry, eighth confirmation), M6 FAIL `tampered save replayed clean` — a serve save
  with `decisions[0].tick += 1` replays clean; the clause last passed Dec 20 16:02, before M7's
  windowed-save replay change (1056f2d, `internal/sim/replay.go`+`save.go`). One fix item atop the
  ladder; no DONE until `sh checks/M6.sh` passes.
- **The loop's "fails since" attribution is false a third time; the G3M6 red is the share clause,
  not the tamper fix (2026-12-21 lead run):** 5e96c94 is a PLAN.md-only commit (marks the tamper
  fix `[x]`), and the only code in 58dace8..5e96c94 is 6d0ac19 (per-tick `states` hashes for
  windowed replay — no share or pace code, diff verified). Fresh share readings 43 (22:42) and 42
  (00:53) sit below the 47-51 plateau with a PASS recorded at 58dace8 between them: confirm
  flake-vs-shift with clean low-load re-runs, then attack the engine's share path (slowness
  fallback rate, `ModelShares`) or the check's bounded 300 s best-sample window; the 45 threshold
  and 88.9 ceiling stay (standing M6-closeout ruling). The open item was rewritten from the false
  "5e96c94 broke it" premise; no re-verify item — the open regression item already gates this
  check, and a second item of its kind may not queue while it is open.
- **No slow-check item while G3M6 is under investigation:** the 5-minute auto day-length yardstick
  is the check the open item attacks; speeding it up now would hide the signal (extends the prior
  M6.sh ruling).