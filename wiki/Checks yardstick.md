# Checks yardstick

- Goal-2 yardsticks: `checks/M1.sh`…`checks/M7.sh`, one per ACCEPTANCE
  milestone; goal 1's `checks/M1–M8.sh` retired by the PLAN `[checks]`
  ruling (M8 deleted, CHECKS.md rewritten). Reports at
  `.git/openloop-evidence/M<m>.txt`, artifacts under /tmp/opencode.
  **verified** (all seven pass `sh -n`; `sh checks/M1.sh`, `sh checks/M2.sh`,
  `sh checks/M3.sh`, `sh checks/M4.sh`, `sh checks/M5.sh`, `sh checks/M6.sh`
  and `sh checks/M7.sh` → exit 0 on the current tree — M1–M7 all closed;
  each was seen to exit 1 on the tree before its milestone landed — the
  red-until-closed property).
- M1.sh proves the closed milestone with tile-pixel census (grass/tree/water
  counts, not a colour count — LESSONS) + vendored-file/static greps + serve
  lines + SIGTERM port close. It can fail: sabotaged copy (no `PIXI.Application`
  in app.js) → exit 1; uniform-image census → `FAIL: census: map not drawn`.
  **verified** (both controls run).
- M4–M7 compare against GOAL.md/ACCEPTANCE.md reference values (save-contract
  keys `memories`/`relations`/`decisions[].source`/`hashes`, feed source
  marks, `VERSION` 0.2.0, README coverage) — never against this program's
  own output. **verified** — all four turned green when their milestone
  landed (M7: `M7.sh: PASS (all checks)` 2026-12-19; CHECKS.md records the
  fail-on-the-old-tree runs). M2's and M3's
  yardsticks are green and gate their milestones (CHECKS.md records both
  fail-on-the-old-tree runs).
- Machinery: headless-Chrome screenshots (`chrome-headless-shell` + PIL
  census) and playwright-core taps (`/tmp/opencode/uitest`, chromium-1260)
  for page behaviour; httptest/python fake OpenAI servers for model checks —
  never a real model, no human action. The old "no browser exists on this
  machine" claim is **ruled out** (PLAN Contracts pin both, 2026-12-19).
- ci.yml (rewritten by the devops 1/3 item) runs `./verify.sh` plus a
  yardstick step per closed milestone (devops 1/3 ruling — each closing
  session re-adds its own): M2/M3 guarded on this box's browser/census
  machinery, M4/M5/M6 unconditional, M7 guarded on PyYAML; the step says so
  and stays green where the machinery is absent, the dev box runs it for
  real. GOAL "Done means" (terrain check + slow-model test in CI) is
  carried by the M3/M5 steps.
- Related: [[Walking skeleton]], [[Serve probe]].
