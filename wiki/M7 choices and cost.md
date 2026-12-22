# M7 choices and cost

Goal-4 M7 (GOAL outcome 5, ACCEPTANCE M7): the model-steered village's choices and
their cost are visible. Check `checks/G4M7.sh` — closed 2026-12-22, rc 0
(`.git/openloop-evidence/G4M7.txt`, MILESTONE-MET).

- **Ask budget** **verified** (our build): seed-1 4320-tick stock run asks 112.5
  per villager per game day (2167 decision + 1208 plan = 3375 / 30 days) ≤ 10 ×
  max population 20; pinned by literal-named cmd `TestVillageAskBudget` and the
  yardstick's `asks.per_day <= 10 * max population` jq leg.
- **Selected panel** **verified** (our build): `renderSel` (web/app.js) now shows
  `Job · <job>`, home as `sleeps outside` while `home` is null else `home · <kind>`
  (from `s.buildings[v.home]`), and `Family · <names>`; driven headlessly through
  tools/oe-mapshot on `checks/fixtures/g4-m7.json` (g4-m5.json's real seed-1
  capture + PLAN contract fields injected — test data per PLAN's fixtures ruling).
  `TestG4M7SelPanelJobHomeFamily` seen red on the old renderSel (`selected panel
  must show "sleeps outside": got "MiraNow · idleFood · carry 3…"`).
- **Feed proposals with reasons** **verified** earlier at M6: `TestBadProposals` +
  G4M6.sh pin every refusal reason on the feed under the model mark; the M7
  yardstick's feed leg injects the GOAL example line and checks it renders.
- **Job-none panel on the live page** **verified** (our build, 2026-12-22): the
  fix item's CDP check (`serve --seed 1 --port 8792` + chrome-headless-shell,
  click `vrow-0`, read `#sel` innerText) passes on HEAD 3ebbbfc — 4/4 runs
  `jobhomefamily:true` rc 0, panel text `Mira | Now · sleep | … | Job · none |
  sleeps outside` (family row absent because Mira's `family` is `[]`, nothing to
  show). The `[ux]` M8-1222-0103 play's `02-after-click-row.png` (panel with no
  job row) **ruled out** as a current defect: that session's binary was built
  before the renderSel job/home/family lines landed in 2835611.
- State contract fields `job`/`is_child`/`home`/`family` ride `/api/state` since
  M1a (server.go, `village_state_test.go`) — [[Village world]], [[Villager list]].