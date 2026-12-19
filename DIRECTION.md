# DIRECTION

**Focus:** Close M2 — `sh checks/M2.sh` green: whole map visible at 390×844, no sideways scroll, tap selects / empty-ground tap clears, 1280×800 map-left/panel-right. Start from the known root cause (wiki [[Phone layout]]): the canvas spans the full viewport — size it to the map area before taps.
**Parked:** M3–M7 (terrain, memory/relations, model mode, replay extension, release prep) — their yardsticks are red by design until each milestone closes; no `[ux]` polish before the M2–M3 group closes.
**Watch:** Hand-run `sleep`/`curl`/`python3 -` (30/25/24 calls) repeat what `tools/oe-probe` + `tools/oe-mapshot` already automate — sessions must use them (TOOLS.md), no new tool item; CHECKS.md's M2 "Red today: no viewport meta" line is stale (M2a added the meta; M2 now fails on tap-select + panelRight).
**Rulings:**
- The M2/M6 yardstick failures are the designed red-until-closed gates for open milestones, each covered by the existing unchecked M2/M6 items — no separate fix items added (skip rule).
- The canvas-sizing root cause is folded into the M2 item (verified: panelRight fails even on HEAD, wiki [[Phone layout]]/NOTES) — the fix belongs to M2, not a new increment.
- No new `tool:` item: oe-probe/oe-mapshot already cover the repeated hand serve/page jobs; the fix is sessions using them, said in Focus/Watch above.
- ci.yml stays free of `checks/M*` steps until the session closing M2/M6 re-adds its own (devops 1/3 ruling, now recorded on both items).
- No re-verify item: the M2 failure contradicts no `- [x]` claim (M2a claimed structure only and its check never asserted panelRight; M1b's tap claim was the oe-mapshot headless hit-test, a different surface).
- Project rulings live in PLAN.md § Rulings (PixiJS vendoring, getContext scoping, tag/release = human act, VERSION manifest, headless browser, goal-1 yardsticks) — all still hold, unchanged.
