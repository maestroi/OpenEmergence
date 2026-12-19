# Checks yardstick

- `checks/M1.sh`…`checks/M8.sh` exist — one headless script per ACCEPTANCE milestone, each report
  at `.git/openloop-evidence/M<m>.txt`, artifacts under /tmp/opencode, M7 uses a fake OpenAI HTTP
  server (never a real model). **verified** (all eight pass `sh -n`).
- M1.sh passes against the current build: `sh checks/M1.sh` → exit 0, ends
  `M1.sh: PASS (all checks)`; it can fail — a copy expecting `seed 43` against the `seed 42` log
  exits 1 (`FAIL: first log line is not 'seed 42'`). **verified** (ran both).
- M2–M8 all pass today (`sh checks/M2.sh`…`sh checks/M8.sh` → exit 0, reports in
  `.git/openloop-evidence/`); M8 closed 2026-12-19 (Dockerfile + README + TRY-IT.md;
  ci.yml already ran the outcome-2/4 steps). **verified** (ran each; M8 was red first
  on the missing Dockerfile — `FAIL: Dockerfile missing or does not run serve` exit 1).
- No browser exists on this machine, so M3/M4 lean on headless proxies (served assets, state API,
  tick pacing, control endpoints) per the DIRECTION.md ruling; the `[ux]` plays are the real render
  proof. **theory** (DIRECTION.md ruling, not yet exercised).
- Related: [[Walking skeleton]].
