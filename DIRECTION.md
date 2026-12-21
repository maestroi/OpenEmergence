# DIRECTION — OpenEmergence goal 3, "villagers who plan their day"

**Focus:** the one open item — the M6 tamper regression: a serve save with `decisions[0].tick += 1` replays `replay ok` instead of `tick N differs` exit 1; restore per-tick verification on plain (baseTick 0) saves without weakening G3M7's autosave-replay leg, proof `sh checks/M6.sh` exits 0. Then re-run the DONE gate's set and create DONE with fresh evidence.
**Parked:** the DONE file until M6 passes (GOAL outcome 9 rides on it); no tool item (sleep/curl are in-check polling waits, sessions drive serve via oe-probe); no slow-check item — M6.sh is the check under investigation, speeding it up would hide the signal; no re-verify item — the goal-2 M6 item is archived and the fix item already carries the fresh-run evidence.
**Watch:** stale-FAIL-registry, eighth confirmation — M5 and donegate registry FAILs are stale (fresh PASSes), but M6's was NOT: its tamper clause broke silently after a milestone close (M7 replay change, no gate re-ran M6.sh in between). Fresh runs of recorded-FAIL checks are the only truth; a green milestone does not protect an earlier goal's yardstick.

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
- **M6 tamper red is fresh, not stale (2026-12-21 lead run):** fresh runs of the three registry
  FAILs — M5 PASS (after killing stale QA serves on ports 8974/8978 by exact PID), donegate PASS
  (stale-registry, eighth confirmation), M6 FAIL `tampered save replayed clean` — a serve save
  with `decisions[0].tick += 1` replays clean; the clause last passed Dec 20 16:02, before M7's
  windowed-save replay change (1056f2d, `internal/sim/replay.go`+`save.go`). One fix item atop the
  ladder; no DONE until `sh checks/M6.sh` passes.
