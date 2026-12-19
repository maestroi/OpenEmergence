# DIRECTION

**Focus:** Close the M3 group, rung M3a first — Terrain rule tests for seeds 1–20 (lakes, river, no lone water); proof: `go test ./internal/sim -run 'TerrainLakes|TerrainRiver|TerrainNoLoneWater' -count=1` (then M3b, then M3: `sh checks/M3.sh`). wiki [[Checks yardstick]]: the yardstick's Terrain assertions are already written against GOAL.md — land tests that satisfy them, never relax the yardstick.
**Parked:** M4–M8 and the `[ux]` play — yardsticks red by design until each milestone closes; no polish or model-mode work before the M3 group closes.
**Watch:** M6 yardstick red by design (recorded: `FAIL: save does not cover memories/relations/source/hashes`) — covered by the M6 item; never add fix items for designed reds. Sessions keep using tools/oe-probe + tools/oe-mapshot for serve/page jobs, not hand-run sleep/curl. The registry's never-run "plan" checks are goal-1/archived entries — ignore them.
**Rulings:**
- The M6 yardstick failure is the designed red-until-closed gate for the open M6 milestone, covered by the existing unchecked M6 item — no separate fix item added (skip rule).
- M2 closed 2026-12-19: `sh checks/M2.sh` PASS recorded (viewport meta, 390×844 tap-select/clear, 1280×800 desktop); the M2 half of the earlier red-gate ruling and the canvas-sizing fold-in ruling are spent.
- ci.yml carries the guarded `sh checks/M2.sh` step the M2 session re-added; no other `checks/M*` steps until the session closing M6 re-adds its own (devops 1/3 ruling).
- No new `tool:` item: oe-probe/oe-mapshot already cover the repeated hand serve/page jobs; the fix is sessions using them, said in Watch above.
- No re-verify item for M6: the failing save-contract keys contradict no `- [x]` claim (M6 is unchecked; its yardstick was never green).
- `[devops] Release prep`'s check was weak (CHANGELOG-header grep alone passes while the README still lacks goal-2 coverage → false green); strengthened inline in PLAN.md to grep the README's feature coverage, noted in CHECKS.md. No fix item added: the unchecked `[ux]` item blocks new fix/re-verify/[ux] items this run.
- The registry's never-run "plan" checks (M1/M1a/M1b/M2a-headless/M7a/M8/tool-oe-probe gates) are goal-1/archived entries, not current plan items — no action, no items added for them.
- Project rulings live in PLAN.md § Rulings (PixiJS vendoring, getContext scoping, tag/release = human act, VERSION manifest, headless browser, goal-1 yardsticks) — all still hold, unchanged.
