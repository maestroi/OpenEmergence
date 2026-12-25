# DIRECTION — goal 5, "a village you can play with"

**Focus:** the goal is met and DONE is re-claimed at HEAD d8a31a9 — this run's proof:
`./verify.sh` → `verify: OK` (fresh, cmd 377.9s ok); the loop's records stand for the
rest (152 pass; the two tag-gated checks pass under a temporary local release tag; the
20:33 gate's sole failure — the stale root `./openemergence` — refreshed and re-ran green
20:52:21). Only the human merge/tag of v0.5.0 remains; if the DONE gate reds a check, fix
that named check at HEAD — plan nothing else.

**Parked:** no fix/speed/tool/re-verify items — PLAN.md holds no `- [ ]` and no `- [!]`
item; donegate.sh runs no yardsticks (sixth read); the release-prep milestone is not
weak-check-only (M8.sh's fresh-clone legs back it), so no strengthening increment.

**Watch:** the loop's records lag the tree — the 20:33 "1 check fail" was a point-in-time
stale-binary gate failure that healed the moment the gitignored root binary was refreshed;
trust the log and the tree. No product-side red remains at HEAD.

**Rulings:**

- **Release is proven locally, never by a human act.** GOAL's "release on tag v0.5.0" and the
  image publish are human acts (a person merges/tags); a check that needed a pushed tag could never
  pass. The devops pipeline item and M8 therefore prove: workflow files exist and parse, the
  release workflow carries the GitHub Release + `ghcr.io` steps, a fresh-clone build prints the
  manifest version, and CHANGELOG/README carry the 0.5.0 content. ACCEPTANCE M8's CHANGELOG leg is
  proven by the release-prep item's mandated check (no two items share a check), so `G5M8.sh`
  omits it; `G5M3.sh` carries the identity leg only, the refusal leg being M3b's check.
- **No Docker daemon on this box** (`docker info` rc 1): M7 proves the container headlessly —
  `docker stack config -c deploy/stack.yml` (works daemon-less, verified rc 0), `/healthz`,
  autosave→resume continuity, and a non-root `USER` in the Dockerfile (built with
  `CGO_ENABLED=0 go build` on a copy per LESSONS). No check claims a `docker run` it did not make.
- **[ux] play is the check**: the owner/password/AI plays have no shell command; the tester's blind
  session in the real browser is what passes or fails them.
- **ACCEPTANCE.md's goal-4 leg quoted superseded numbers; corrected to T2** (2026-12-22, lead): the
  line said "no starvation, ≥3 houses, pop ≥25 [known: goals/04 GOAL.md]", but TICKETS T2 (the
  user's own urgent goal change, 2026-12-22) superseded outcome 1's numbers — village-survives =
  run-completes + ≥15/20 alive + ≥1 house + deaths-with-cause, proven by `checks/G4M1.sh`. The line
  now quotes T2; a goal-5 check that demanded the strict legs would chase numbers the user retired
  and food balance is goal 6's non-goal.
- **Ladder items are plain `- [ ]` lines** (2026-12-22, lead): the bootstrap wrote every item as a
  numbered, backtick-wrapped line (`1. `- [ ] …``), which the loop's item parser does not see —
  three lead runs reported "plan exhausted" with all 27 milestones still open and no session could
  ever start the work. Converted to the canonical `- [ ]` format: same 27 items, same order, same
  checks, nothing added, merged or dropped. New items must use the plain format.
- **donegate.sh runs no yardsticks** (2026-12-23, lead run, confirmed six reads): the 42-line
  script's header says "this script runs none itself"; its body is the M1–M8 existence/parse ladder
  (`test -f` + `sh -n`) and the ci.yml token assertions only. The loop's "re-runs 8 (M1.sh…)" note
  is a static-reference artifact; no speed item is planned from it, and the 8m CI-regression check
  stands as is.
- **The stale M8 FAIL is confirmed stale by direct re-run, no item filed** (2026-12-23, lead run
  5): `sh checks/M8.sh` → rc 0 `M8.sh: PASS (all checks)` at HEAD 94d3249 (Dockerfile carries
  `CMD ["serve"]`, `USER oe`, `ENV OPENEMERGENCE_ADDR=0.0.0.0`); the loop's 9h50m-old record
  predates the fix — same shape as the run-4 ruling above, now with fresh evidence; the DONE gate
  re-confirms.
- **M8 FAIL stale a third time; never-run list is archived greens; no item filed** (2026-12-23,
  lead run 6): `sh checks/M8.sh` rc 0 at e72b4b8 (fresh-clone build reproduces `--version =
  0.5.0`), the 12h47m-old record and the 46+ never-run `plan …` entries predate the archiving;
  the 45 earlier-goal checks wait for the DONE gate, which re-runs them.
- **DONE created; plan exhausted with every item green** (2026-12-23, lead run 6): `./verify.sh`
  → verify: OK; `sh checks/G4M1.sh` → PASS (17 survivors ≥ 15, 1 house, deaths-with-cause = GOAL
  outcome 7 per T2); outcomes 1–6 backed by the loop-closed M6 gate (19:34), the green M9 [ux]
  plays and recorded QA notes; every GOAL criterion met, tag/release proven locally per the
  standing ruling, so DONE holds the evidence and the loop's remaining work is only the human
  merge/tag of v0.5.0.
- **DONE re-claimed after the sole gate failure healed** (2026-12-23, lead run 7): the 20:33 gate
  red was the stale gitignored root `./openemergence` (prebuilt binary, not a source defect); the
  regression item refreshed it and the loop re-ran the gate green at 20:52:21, and the fresh
  `./verify.sh` at d8a31a9 → verify: OK. Every recorded check passes (152 + the two under a
  temporary local tag, which count as passing per the release ruling), so DONE holds the
  evidence and no plan change was made.
