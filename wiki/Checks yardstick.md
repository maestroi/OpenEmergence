# Checks yardstick

- Goal-2 yardsticks: `checks/M1.sh`…`checks/M8.sh`, one per ACCEPTANCE
  milestone; goal 1's `checks/M1–M7.sh` retired by the PLAN `[checks]`
  ruling (CHECKS.md rewritten), and `checks/M8.sh` — deleted with goal 1 —
  revived 2026-12-19 by the done-gate regression (the gate's "plan M8 CI,
  Docker and docs" entry and the [checks] rung require the file to exist and
  pass; NOTES.md records the layout change). Reports at
  `.git/openloop-evidence/M<m>.txt`, artifacts under /tmp/opencode.
  **verified** (all pass `sh -n`; `sh checks/M1.sh`…`sh checks/M8.sh` → exit 0
  on the current tree — M1–M7 all closed, M8 green on its first run; each was
  seen to exit 1 on a deliberately wrong tree — M8: Dockerfile deleted →
  `FAIL: Dockerfile missing`; README `Pause` stripped → `FAIL: README does
  not cover 'Pause'`).
- M1.sh proves the closed milestone with tile-pixel census (grass/tree/water
  counts, not a colour count — LESSONS) + vendored-file/static greps + serve
  lines + SIGTERM port close. It can fail: sabotaged copy (no `PIXI.Application`
  in app.js) → exit 1; uniform-image census → `FAIL: census: map not drawn`.
- **verified (our build, 2026-12-21)**: PR #5 (graphics-basic, merge 5463806)
  replaced flat tile colours with atlas sprites, so the M1/M3 censuses were
  re-recorded against the merged palette: the world is paused near tick 0
  (night tint `0x101947 @ .56`) and the counts match the night blends
  (atlas ⊕ tint, ±3) of `web/art` — meadow grass `(168,207,104)→(83,105,86)`,
  grove canopies `(38,96,84)/(36,72,80)`, edges water-bank `(244,207,135)→(116,105,99)`
  (water tiles draw banked over, so the bank is the lake signature). Capture
  needs `--enable-unsafe-swiftshader --virtual-time-budget` (WebGL atlas draw;
  a plain `--disable-gpu` shot is blank). `sh checks/M1.sh` / `M3.sh` → PASS.
  **verified** (both controls run). **corrected 2026-12-25**: that row-0 pin
  counted path sand, not the lake — `(244,207,135)` is edges.png row 0, the
  frame `edges.path+path` draws for paths (`edges.water+water` draws row 1,
  the blue `(51,158,187)`); the 2026-12-21 green measured path pixels (36543
  at 8b7c03e), and on a fresh world the rule `layout` leaves them unworn
  (`paths` absent from /api/state), so the pin could never hold again. The
  censuses were re-pointed to the drawn bank's measured night blend
  `(32,84,122)` in a 1280x1400 view (lakes inside the desktop 2x-zoom camera
  window); **verified** (our build: `sh checks/M1.sh`/`M3.sh` PASS; panning the
  camera over a lake shows 23458 px of `(32,84,122)`; negative control: water
  overlay removed in a scratch copy → `water bank pixels 0` FAIL; atlas sheets
  unchanged since 14a4cce — the row-0 pin was mislabelled from birth).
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
- **verified (2026-12-24, fixed the same day):** `checks/M2.sh` hardcoded
  `/tmp/opencode/uitest/node_modules/playwright-core` with no offline
  fallback (unlike G3M4/G3M6/G5M2b, which restore from the local npm cache),
  so a /tmp prune killed the yardstick (`FAIL: playwright machinery
  missing`) while the chromium cache survived. The standing fix item landed:
  M2.sh now resolves playwright-core from `/tmp/opencode/uitest/node_modules`
  or `/tmp/opencode/node_modules`, and when both are gone restores it with
  `npm install --prefix /tmp/opencode/uitest --offline --no-audit --no-fund
  playwright-core` (tarball in `~/.npm/_cacache`, no network) before the
  guard. Item check `rm -rf /tmp/opencode/uitest/node_modules && sh checks/M2.sh`
  → `M2.sh: PASS (all checks)` rc 0; negative control (a copy with both
  candidate roots missing and npm off PATH) → `FAIL: playwright machinery
  missing … offline npm restore … failed` rc 1 — the guard still dies when
  the offline restore cannot run, so the check stays falsifiable.
- ci.yml (layout changed 2026-12-19 by the done-gate regression; the older
  "yardstick step per closed milestone" layout is **ruled out** — superseded)
  runs `./verify.sh` plus direct `go test ./internal/sim -run Terrain`
  (seeds 1–20) and `./internal/llm -run SlowServer` steps with a `^--- PASS`
  guard; it carries no `checks/M` reference. GOAL "Done means" (terrain +
  slow-model in CI) is carried by those two steps.
- The done-gate test (`TestDonegateYardstickRunsTheWholeDoneGate`) skips
  where the dev-box headless Chrome is absent (`headlessChrome()` gate:
  wrapper stat + `--version` run) — **verified** 2026-12-19: GitHub run
  50532133461 failed verify.sh exactly there (`FAIL: checks/M1.sh failed`),
  reproduced locally (fresh clone, stripped HOME, setsid, stdin /dev/null →
  same FAIL), and after the fix the same runner sim → `verify: OK`. The
  yardsticks themselves stay strict dev-box gates; the guard pattern is the
  one the wiki already recorded for machinery-dependent checks. **our build:
  the skip behavior is pinned by `donegate_env_test.go` (fake-HOME nested
  run → SKIP + exit 0; positive pin only where the full machinery exists).**
- The re-filed done-gate regression ("5 check(s) fail at the DONE claim",
  loop run reported `sh: 1: Syntax error: Unterminated quoted string`) is
  **ruled out** as a repo defect: that error reproduces exactly when the gate
  command is truncated at the first inner backtick — dash fails parsing the
  unterminated quote (rc 2) before openloop starts — while the verbatim gate
  command → "gate: every acceptance check passes" rc 0 and all 5 listed checks
  exit 0 on the current tree. **verified** (commands run in-tree 2026-12-19;
  the loop's commits since the green touched only notes/playbook).
- `checks/donegate.sh` (2026-12-19, PLAN `[checks]` item; de-duplicated
  2026-12-22, fix item): the old shape re-ran the whole done-gate set — M1 ×3,
  M2, M8 — which is **ruled out**: the DONE gate re-runs every yardstick on its
  own, so the script now runs no yardstick and keeps only the uncovered
  surfaces — the M1–M8 syntax ladder (`test -f` + `sh -n`, m=1..8) and the
  ci.yml assertions (YAML parse, push/pull_request/setup-go/verify.sh greps,
  no `checks/M` reference) — first failing assertion fails it; report
  `.git/openloop-evidence/donegate.txt`. **verified** (our build: in-tree run →
  rc 0, 0.05s, two PASS rungs; `cmd/openemergence/donedup_test.go` red on the
  pre-fix tree — `donegate.sh still references a yardstick ("checks/M1")` —
  green after; /tmp git-init copy with a goal-2 yardstick deleted → `FAIL:
  checks/M8.sh missing` rc 1; all three `TestDonegate*` pass). The item's
  check: `sh checks/donegate.sh && ! grep -qE "checks/M[0-9]" checks/donegate.sh`
  → rc 0 on this tree. The test/docs alignment follow-up (ef1d08c, comment-only)
  restated `donegate_test.go`'s `TestDonegateYardstickRunsTheWholeDoneGate`
  comment and skip message as the reduced gate (the CHECKS.md bullet and this
  article were already aligned in f3aa01c); the headlessChrome skip stays —
  `TestDonegateTestSkipsWithoutHeadlessChrome` pins it. **verified** (our
  build: the item check PASSes, 0.06s).
- Goal-3 yardsticks (2026-12-19, PLAN `[checks]` item): `checks/G3M1.sh`…
  `G3M8.sh`, one per goal-3 ACCEPTANCE milestone; reports
  `.git/openloop-evidence/G3M<m>.txt`, artifacts /tmp/opencode, serve jobs via
  `tools/oe-probe`, page geometry via playwright-core (390×844), fake python
  OpenAI servers only (ports 8961-8969, 8981-8992). Each pins GOAL/ACCEPTANCE
  reference values (≤80 asks/game day, `/props` total_slots 8 cap, max_tokens
  300/600, share thresholds 70%/45% (G3M6's slow-fake leg recalibrated from
  90% — >90 unreachable, ceiling 88.9%, plateau 47-51%, see [[Auto pace]]),
  3 game days, <1 MB autosaves,
  `window.__nameBoxes` non-overlap), never this program's own output; unit
  gates use the literal-name `^--- PASS` pattern (TestPlanSteps,
  TestAskRules, TestRoutineRules, TestRequestFields, TestPlanSurface,
  TestSlotsLine, TestNoPropsSlots, TestModelPanel, TestAutoPace, TestAutoTune,
  TestAutosaveResume). **verified** all 8 red on the pre-goal-3 tree for their
  missing feature (FAIL lines in NOTES.md 2026-12-19); goal-2's `M1..M8.sh` +
  `donegate.sh` untouched and green. CHECKS.md documents them as prose (red
  yardsticks are not gate bullets until they close).
- ci.yml literal-name gates must anchor `-run` regexes with `$`
  (`TestPlanSteps$|TestAskRules$|...`): **verified** 2026-12-20, `go test -run`
  is unanchored, so bare `TestAskRules` matched 9 more sim tests → 11 PASS
  lines against the `^3$` count guard (CI run 50690118956 red); anchored →
  exactly 3 (our build, measured). The same fix added the outcome-3 gate
  (`TestSlotsLine$|TestNoPropsSlots$` vs `^2$`) that GOAL outcome 3 lacked.
  Proof is the real runner: `openloop ci` → `ci: green` (2026-12-20).
- M7.sh's "no binaries/saves/metrics committed" clause (line 55) greps
  `\.png$` over `git ls-files` — written at 92a1551 (2026-12-20) when 0 PNGs
  were tracked. PR #5 (merge 5463806, 2026-12-21, a human act) added 24 legit
  PNGs (web/art atlas sheets the page loads at runtime via `art.js`, docs
  screenshots), so the clause has failed on every commit since the merge —
  including dcb7868, before the "[fix] re-record page assertions" item's first
  commit (8b7c03e touches no M7/png surface). **verified** (`git ls-tree -r`:
  92a1551 → 0 png, 5463806^1 → 0, 5463806 → 24; `sh checks/M7.sh` → `FAIL: a
  binary/save/metrics file is committed`). The loop's "M7 passed before this
  item" baseline predates the merge. The "[fix] re-record page asserts" item
  (PLAN Rulings 2026-12-21) then aligned the gate in place: tracked PNGs are
  allowed only under `web/art/` (the GOAL-mandated atlas) and `docs/` (screenshots
  the docs READMEs embed); any other committed PNG, binary, save or metrics file
  still dies. **verified**: staged root `stray-test.png` → `FAIL: a stray PNG
  outside web/art/ or docs/ is committed` rc 1. G3M8.sh's equivalent clause
  deliberately omits `\.png$`.
- Goal-4 yardsticks (2026-12-21, PLAN `[checks]` item): `checks/G4M1.sh`…
  `G4M8.sh`, one per goal-4 ACCEPTANCE milestone; reports
  `.git/openloop-evidence/G4M<m>.txt`, artifacts /tmp/opencode, serve jobs via
  `tools/oe-probe` (ports 8943-8948), page jobs via `tools/oe-mapshot` on a
  live `/api/state` extended to the goal-4 contract, fake python OpenAI server
  only for G4M6 (targets read from the live seed-1 map, never hard-coded).
  Each pins GOAL/ACCEPTANCE reference values; unit gates use the literal-name
  `^--- PASS` pattern (TestVillageWorld, TestJobsByNeed, TestBadProposals,
  TestVillageAskBudget). **verified** all 8 red on the pre-goal-4 tree for
  their missing feature (FAIL lines in NOTES.md 2026-12-21); goal 2's and
  goal-3's checks and ci.yml untouched. CHECKS.md documents them as prose
  (red yardsticks are not gate bullets until they close).
- Done-gate regression triage (2026-12-22): five goal-1-era gate entries
  (`plan M2a/M2b/M3b/M2a-phone/M1b-2`) failed the DONE gate because they
  measure the goal-1 stock world (10 villagers, `survivors: 10`, asks ≤80/day
  total, every button ≥44px) and GOAL-4 starts "20 villagers" with outcome 5's
  10-per-villager-day cap. **verified** (our build): `run --seed 1 --ticks 600`
  → `survivors: 20`, @3000 → 17; `/api/state` `len(villagers)==20`, tiles 4096;
  `asks.per_day` 122.8 (= 6.1/villager ≤ 10); phone 390×844 scrollWidth 390 ==
  innerWidth 390 with `#personTab/#close/#follow` at height 0 (GOAL-mandated
  hidden tabs). Retired via CHECKS.md bullets; successors green: M2 yardstick
  script, M1 economy ratchet, M3 village panels on map, M7 choices and cost
  visible. The `plan fix: refresh the prebuilt` entry was a stale root binary
  (0.3.0 vs VERSION 0.4.0) — rebuild fixes it, no retirement.
- Retirement-mechanics **verified** against `openloop`'s strings: its parser
  regex is `\*\*([^*]+)\*\*\s+retired\s*\(superseded by …\)` — the old name
  cannot contain `*` (the M2b bullet drops `Needs*` to `Needs` to parse), and
  `<new>` only retires when it names an active CHECKS.md bullet (measured:
  "M2 yardstick script" retired its gate; "G4M1 yardstick script" — not a
  bullet name — did not). A stale `oe-m3b` can squat the gate's port after a
  failed leg (bind error makes its `kill` report "No such process") — kill by
  exact PID from `ss -tlnp`.
- Goal-5 yardsticks (2026-12-22, PLAN `[checks]` item): `checks/G5M1.sh`…
  `G5M8.sh`, one per goal-5 ACCEPTANCE milestone; `checks/g5fake.py` the only
  model any of them talks to; reports `.git/openloop-evidence/G5M<m>.txt`,
  artifacts /tmp/opencode, serve ports 8991-8999. Each pins GOAL/ACCEPTANCE/
  PLAN-contract reference values; M5/M6 talk to g5fake via `--llm
  http://localhost:PORT/v1`. **verified** (our build): all 8 red on the
  tree of 2026-12-22 for their missing feature (FAIL lines in NOTES.md:
  M1 no `aside id="admin"`, M2 `GET /api/admin/rules` 404, M3 no `rules`
  command, M4 `--addr` unknown flag, M5 `POST /api/admin/brain` 404, M6
  prompt lacks `distance`, M7 `deploy/stack.yml` missing, M8 VERSION 0.4.0).
  **verified**: M1 closed green 2026-12-23 (`sh checks/G5M1.sh` rc 0); the
  closed item's recorded check `! sh checks/G5M1.sh` was point-in-time and
  re-recorded the same day without it (narrow meta-proof: existence + parse
  + CHECKS.md recording — rc 0; old form rc 1; empty-yardstick control rc
  1) — never bake a red control into a closed item's check again.
  Measured while writing them (our build, seed-1 1440 stub run): 18/20 alive,
  Tomas/Rosa `died (starved)` with 23/27 food in store — G5M6's stub leg is
  the T2 ≥15 floor, not "no starved line" (that premise is false; PLAN's M6b
  rung check carries the same false leg and must be re-worded by the M6
  item). Autosave file names are `autosave-<seed>-<zero-padded tick>.json`;
  `--day` is real time per game day (`--day 6` is rejected: "must be auto or
  a positive duration" — PLAN's M7a rung check uses `--day 6` and will fail
  at serve start; G5M7 uses `--day 4s`, verified: autosave-1-00000037.json →
  resume tick 41 ≥ 37).
- Goal-6 yardsticks (2026-12-23, PLAN `[checks]` item): `checks/G6M1.sh`…
  `G6M10.sh`, one per goal-6 ACCEPTANCE milestone, stub-only and headless,
  reports to `.git/openloop-evidence/G6M<m>.txt`; G6M7 takes a leg argument
  (`day90`/`day180`/default all), G6M9 runs `./verify.sh` + the goal-5 save
  load, G6M10 asserts VERSION 0.6.0 with its pins re-recorded, ci.yml's
  goal-6 gates, the local build printing it and the README's coverage.
  **verified** (our build, 2026-12-23): all ten `sh -n` clean; G6M1-G6M8 and
  G6M10 red on the pre-goal-6 tree for the missing features (sweep rc 2, no
  focus line, old death lines, VERSION 0.5.0 — FAIL lines in CHECKS.md and
  NOTES.md); G6M9 green by design (goal-5 outcomes already hold). The sweep
  contract the yardsticks pin (startup line + per-seed lines on stderr, CSV
  header, per-setting target defaulting to GOAL outcome 4) is recorded in
  CHECKS.md's goal-6 section — the M1 implementer builds to it.
- T1 load-test knobs golden 34 → 33 (**verified**, our build: measured on
  2026-12-27): the goal-9 done-gate merge of origin/main (PR #31-#36, merge
  6c65880) brought `tidy` with Default 1; the check's loop-fixed rules file
  pins only `town` 0 and `people` 0, so the load world runs tidy-on —
  pre-merge tip 4c65880 prints `survivors: 34` / state 7f74391fdbab12ee,
  HEAD prints `survivors: 33` / state 024c2a1268b43445, HEAD with `tidy` 0
  prints `survivors: 34` / state 7f74391fdbab12ee — tidy alone moved the
  count; 0 deaths, 8 births, all 25 fed, meaning kept; re-recorded in
  CHECKS.md, `TestNatureT1LoadWorld` (tidy-0 twin) still pins 34.
- T1 load-test knobs golden 32 → 34 (**verified**, our build: measured on
  2026-12-25): the merged human releases 0.7.0/0.8.0 moved the count, not the
  water-census item's script-only diff — goal-6 tip d8163fd prints
  `survivors: 32` / state d37c4e1a674e08dc, HEAD prints `survivors: 34` /
  state 8299ebd2f1e0b27e, 0 deaths, 9 births, TestLoadKnobs PASS; re-recorded
  in CHECKS.md with the goal-6-tip comparison as the reference leg.
- Related: [[Walking skeleton]], [[Serve probe]], [[Village world]] (the
  goal-4 M1a alignment: yardsticks that measured at 10 villagers now pass
  `--villagers 10` explicitly, ruling in NOTES.md 2026-12-21).
