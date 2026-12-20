# DIRECTION — OpenEmergence goal 3, "villagers who plan their day"

**Focus:** the M5 rework item — make `sh checks/G3M5.sh && sh checks/G3M5.sh` pass; the lead run
confirmed it red twice on HEAD 8538e4d (14:30 evidence + my run, both "villagers starved against
the careless model") with no engine commit since 3dbedb6, so the arrival-pick fix is unstable as
built and the rework's no-multi-run-variance mandate is live. Then (T1) load-test knobs, then M6a.
**Parked:** M6–M9, T1b and the remaining `[ux]` plays until M5 closes (T1b also until M6b); the
`- [!]` M1b-2 marker is stale bookkeeping — never restate it; never-run `plan ...` gate entries stay
with the DONE gate; no new tool item (see Rulings).
**Watch:** G3M5 evidence contradiction — the closing session's "×3 PASS" vs two FAILs on the same
tree; keep the accumulated bounded-polling pattern (NOTES M4c rework) so single-sample flakiness
cannot recur. Fifth confirmation of stale FAIL records: M5 03:05 / M6 23:22 / done-gate 09:08 vs
fresh M5.sh + M6.sh PASS on HEAD post-engine-change and donegate.txt 14:26 PASS.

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
- **M5 re-verified on HEAD 0298dba (2026-12-20, lead run):** `sh checks/M5.sh` → "M5.sh: PASS
  (all checks)" rc 0 — goal 2's M5 yardstick survives the M4b-1/2 model-first cadence and the
  10 s `--llm-timeout` default; this supersedes the "M5 03:04 record stale" ruling with the
  stronger evidence it needed (the 04:01 evidence predated those changes). `./verify.sh` re-run
  the same HEAD → "verify: OK" (cmd 270 s). No fix item; the stale M6 (10:49) and done-gate
  (12:06) PASS records need no re-runs either.
- **No tool item and no slow-check item this review:** the 22 `sleep` calls are wall-clock waits
  inherent to the share yardsticks, now scripted as bounded polling inside `checks/G3M4.sh`
  (sessions drive serve via `tools/oe-probe`, not by hand); the 4-minute G3M4 double run stays —
  two consecutive runs are the stability proof the M4c QA-FAIL demanded, not a slow-check fix
  candidate.
- **Stale goal-2 FAIL records confirmed stale (fifth confirmation, 2026-12-20 lead run):** their
  fresh PASS evidence (M5.txt 12:27, M6.txt 10:49) predated the 14:21 M5 engine change, so M5.sh
  and M6.sh were re-run on HEAD 8538e4d → both "PASS (all checks)" rc 0, closing the gap;
  done-gate needs no re-run — donegate.txt 14:26:42 postdates every engine change and says PASS.
  `./verify.sh` → "verify: OK". The loop's 03:05/23:22/09:08 FAIL records need no fix items.
- **G3M5's red is the rework item's work, not a fix-item target (2026-12-20 lead run):** two
  consecutive FAILs on the same tree (14:30 evidence + lead run, both "villagers starved against
  the careless model") contradict the closing session's "×3 PASS"; no engine commit since 3dbedb6,
  so the arrival-pick fix is unstable as built — the open M5 rework item (check: G3M5 ×2) already
  covers it, so no new fix item per the one-failing-check rule. T1 (normal, filed): knobs go ahead
  of M6a, the load test after M6 (it needs M6b's auto tuning); goal-4 births ruling recorded until
  then — the load test turns births off or records population over time (TICKETS T1's own note).
