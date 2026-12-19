# Checks yardstick

- Goal-2 yardsticks: `checks/M1.sh`…`checks/M7.sh`, one per ACCEPTANCE
  milestone; goal 1's `checks/M1–M8.sh` retired by the PLAN `[checks]`
  ruling (M8 deleted, CHECKS.md rewritten). Reports at
  `.git/openloop-evidence/M<m>.txt`, artifacts under /tmp/opencode.
  **verified** (all seven pass `sh -n`; `sh checks/M1.sh` → exit 0 on the
  current build; M2–M7 each exit 1 on the current tree for their missing
  feature — the red-until-closed property).
- M1.sh proves the closed milestone with tile-pixel census (grass/tree/water
  counts, not a colour count — LESSONS) + vendored-file/static greps + serve
  lines + SIGTERM port close. It can fail: sabotaged copy (no `PIXI.Application`
  in app.js) → exit 1; uniform-image census → `FAIL: census: map not drawn`.
  **verified** (both controls run).
- M2–M7 compare against GOAL.md/ACCEPTANCE.md reference values (Terrain rule
  tests named by M3a/M3b, save-contract keys `memories`/`relations`/
  `decisions[].source`/`hashes`, feed source marks, `VERSION` 0.2.0, README
  coverage) — never against this program's own output. **theory** (they turn
  green only when their milestone lands; the assertions are written against
  the goal text now).
- Machinery: headless-Chrome screenshots (`chrome-headless-shell` + PIL
  census) and playwright-core taps (`/tmp/opencode/uitest`, chromium-1260)
  for page behaviour; httptest/python fake OpenAI servers for model checks —
  never a real model, no human action. The old "no browser exists on this
  machine" claim is **ruled out** (PLAN Contracts pin both, 2026-12-19).
- Known follow-up: `.github/workflows/ci.yml` still runs goal 1's
  `checks/M2.sh`/`checks/M6.sh` steps, which are red until M2/M6 close;
  the `[devops]` item owns the ci.yml rewrite (GOAL "Done means": terrain +
  slow-model steps land with M7).
- Related: [[Walking skeleton]], [[Serve probe]].
