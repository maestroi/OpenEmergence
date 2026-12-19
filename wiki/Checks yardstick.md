# Checks yardstick

- `checks/M1.sh`…`checks/M8.sh` exist — one headless script per ACCEPTANCE milestone, each report
  at `.git/openloop-evidence/M<m>.txt`, artifacts under /tmp/opencode, M7 uses a fake OpenAI HTTP
  server (never a real model). **verified** (all eight pass `sh -n`).
- M1.sh passes against the current build: `sh checks/M1.sh` → exit 0, ends
  `M1.sh: PASS (all checks)`; it can fail — a copy expecting `seed 43` against the `seed 42` log
  exits 1 (`FAIL: first log line is not 'seed 42'`). **verified** (ran both).
- M2–M8 exit 1 today, each for a missing future feature (`run`, `web/vendor/pixi.min.js`,
  `/api/speed`, `--rain-at`, `--save`, `--llm`, `.github/workflows/ci.yml`) — they stay red and
  gate their milestone when it closes. **verified** (ran each; report tails in
  `.git/openloop-evidence/`).
- No browser exists on this machine, so M3/M4 lean on headless proxies (served assets, state API,
  tick pacing, control endpoints) per the DIRECTION.md ruling; the `[ux]` plays are the real render
  proof. **theory** (DIRECTION.md ruling, not yet exercised).
- Related: [[Walking skeleton]].
