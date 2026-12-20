# DIRECTION — OpenEmergence goal 3, "villagers who plan their day"

**Focus:** M6b — the auto-tuning rung: every 10 real seconds, waits >3 s for a
slot or more waiting than slots → +25% to `--day-max`; none waited and <half
busy → −25% to `--day-min`; auto villagers never fall back for slowness. Check:
`go test ./cmd/openemergence -run TestAutoTune -count=1 -v | grep -q '^--- PASS'`.
Then M6 (`sh checks/G3M6.sh`), then the T1 load test.
**Parked:** M7a/M7, M8a/M8, release prep, M9, both `[ux]` plays and T1's second
increment (it needs M6b's tuning) until the ladder reaches them; never restate
the `- [!]` M1b-2 marker; never-run `plan ...` gate entries stay with the DONE
gate; no new tool item — the curl/sleep calls are serve/fake probes that
`tools/oe-probe` + bounded polling already cover, so sessions drive serve via
oe-probe, not hand curl.
**Watch:** stale-FAIL-registry pattern, sixth confirmation — the loop's registry
keeps old FAIL timestamps after a lead re-run passed them; trust DIRECTION's
rulings plus fresh evidence, and re-run once after any engine commit (done for
T1/M6a this round). Keep the bounded-polling share accumulation (NOTES M4c
rework) so single-sample flakiness cannot recur.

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
- **G3M5–G3M8 red is by design, not a regression:** each yardstick gates future work (G3M5 = the
  open M5 rework's stability gate, its unit gate already green; G3M6–G3M8 = the missing-test gates
  of M6a/M7a/M8); G3M4 closed green with the M4c rework. No `fix:` item is added for them — the
  ladder's own work greens them.
- **M6 replay parity is restored (2026-12-20):** the re-verify item closed 09:22 — the save doc
  gains `plans[{tick,villager,ok,goal,steps,source}]` and `replayBrain` re-runs the engine's
  plan-arrival handler (NOTES "re-verify goal-2 M6"); `M6.txt` 09:41 PASS on the clean HEAD, so
  the loop's 23:22 FAIL record and the 06:30 evidence are stale cache, not an open regression.
- **M1b-2's `- [!]` marker is stale bookkeeping:** attempt 1 timed out (01:27 blocked marker),
  attempt 2 landed the ask budget (per_day 55.4, G3M1 green 09:05, QA-PASS, M1 completed and
  archived); per the loop rules the marker stays `- [!]` — never restate it as a fix, and the
  ladder's next unchecked work is M4c.
- **No tool item and no slow-check item this review:** the 22 `sleep` calls are wall-clock waits
  inherent to the share yardsticks, now scripted as bounded polling inside `checks/G3M4.sh`
  (sessions drive serve via `tools/oe-probe`, not by hand); the 4-minute G3M4 double run stays —
  two consecutive runs are the stability proof the M4c QA-FAIL demanded, not a slow-check fix
  candidate.
- **Stale goal-2 FAIL records confirmed stale a sixth time (2026-12-20 lead run, HEAD 6b5f353,
  after the T1/M6a engine commits):** `sh checks/M5.sh`, `sh checks/M6.sh` and
  `sh checks/donegate.sh` re-run fresh → all "PASS (all checks)" rc 0; the loop's 03:05/23:22/09:08
  FAIL entries are registry staleness, not regressions, and need no fix items. G3M5 turned green
  with the M5 rework close (CHECKS.md), so the prior ruling's G3M5 clause is spent — G3M6–G3M8 stay
  red-by-design gates for M6b/M7a/M8. Next unchecked work: M6b, then M6, then the T1 load test.
