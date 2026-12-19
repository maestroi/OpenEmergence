# Checks yardstick

- Goal-2 yardsticks: `checks/M1.sh`…`checks/M7.sh`, one per ACCEPTANCE
  milestone; goal 1's `checks/M1–M8.sh` retired by the PLAN `[checks]`
  ruling (M8 deleted, CHECKS.md rewritten). Reports at
  `.git/openloop-evidence/M<m>.txt`, artifacts under /tmp/opencode.
  **verified** (all seven pass `sh -n`; `sh checks/M1.sh`, `sh checks/M2.sh`
  and `sh checks/M3.sh` → exit 0 on the current build — M1/M2/M3 closed;
  M4–M7 each exit 1 on the current tree for their missing feature — the
  red-until-closed property).
- M1.sh proves the closed milestone with tile-pixel census (grass/tree/water
  counts, not a colour count — LESSONS) + vendored-file/static greps + serve
  lines + SIGTERM port close. It can fail: sabotaged copy (no `PIXI.Application`
  in app.js) → exit 1; uniform-image census → `FAIL: census: map not drawn`.
  **verified** (both controls run).
- M4–M7 compare against GOAL.md/ACCEPTANCE.md reference values (save-contract
  keys `memories`/`relations`/`decisions[].source`/`hashes`, feed source
  marks, `VERSION` 0.2.0, README coverage) — never against this program's
  own output. **theory** (they turn green only when their milestone lands;
  the assertions are written against the goal text now). M2's and M3's
  yardsticks are green and gate their milestones (CHECKS.md records both
  fail-on-the-old-tree runs).
- Machinery: headless-Chrome screenshots (`chrome-headless-shell` + PIL
  census) and playwright-core taps (`/tmp/opencode/uitest`, chromium-1260)
  for page behaviour; httptest/python fake OpenAI servers for model checks —
  never a real model, no human action. The old "no browser exists on this
  machine" claim is **ruled out** (PLAN Contracts pin both, 2026-12-19).
- ci.yml (rewritten by the devops 1/3 item) runs only `./verify.sh` plus
  guarded per-milestone yardstick steps — M2's and M3's are in (the session
  closing each milestone re-adds its own, skipping where this box's browser/
  census machinery is absent); the slow-model step follows with M7 (GOAL
  "Done means").
- Related: [[Walking skeleton]], [[Serve probe]].
