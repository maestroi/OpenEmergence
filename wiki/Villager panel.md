# Villager panel (M4)

GOAL.md L8: clicking a villager selects it; the panel then shows its name,
hunger/energy/health **as bars**, what it carries, its current action, and its
last 10 decisions with the reason it gave. M4 closes M4a's name/action/carry
panel with the bars and the decision history.

- Bar format: 10 cells, filled = round(value/10), empty `░`, value printed
  after (`Hunger ███████░░░ 70`). Needs are 0–100 (GOAL.md L24, reference
  data), so value/10 is the documented scale. **verified** by
  `TestM4PanelBarsHeadless` (our build): oe-mapshot `--tap 84 84` on
  a fixed 70/60/100 state renders exactly `███████░░░ 70`, `██████░░░░ 60`,
  `██████████ 100`.
- Last-10 cap: the panel renders `v.last.slice(-10)`, one line per decision
  `  t<tick> <action> (<reason>)`; the sim already caps `Recent(i)` at 10.
  **verified** by `TestM4PanelLastTenHeadless` (our build): a 12-entry fixture
  shows `reason02`–`reason11` and drops `reason00`/`reason01`.
- `#sel` gained `white-space: pre-line` in `web/index.html` so the bar lines
  render stacked in a real browser (the oe-mapshot shim sees textContent, not
  CSS — the multi-line layout itself is untested here; **theory** that a
  browser shows it as intended).
- Needs visibly change over time: after ≥1 game day (tick ≥144 at 16×) needs
  differ from the 20/80/100 start. **verified** by `sh checks/M4.sh` (our
  build, live serve): PASS, report `.git/openloop-evidence/M4.txt`.
- Dead end avoided: no DOM-shim extension needed — text bars keep the render
  claim inside oe-mapshot's textContent census (LESSONS: greps can't see
  rendering; the M4.sh grep-only panel proxy is backed by these headless
  tests).

- **our build (2026-12-30): job and home stand in the header.** The
  panels rework moved job/home/tool/knowledge into closed `wa-details`
  sections, whose content `innerText` does not report (only
  `textContent` does) — so a watcher who opened no section saw no job or
  home. `renderSel` now sets an always-visible facts line
  (`Job · <job> · <Home · kind | Has no home and sleeps outside>`) below
  the school line, and the knowledge entry is again
  `Knows · how to build a well`. The Home-section tool line is
  sentence-case `Has a tool`. **verified** (our build: the node panel
  check `jobhomefamily:true` rc 0, `sh checks/G7page.sh` and
  `sh checks/G9page.sh well` rc 0).

Related: [[Event feed and selection]], [[M3 MVP panel]], [[Map render]].