# DIRECTION

**Focus:** The blind `[ux]` play after the closed M2–M3 group (the play is the check; report what feels wrong), then M4a memory — proof: `go test ./internal/sim -run 'Memory' -count=1 -v | grep -q '^--- PASS' && go test ./cmd/openemergence -run 'Memory' -count=1 -v | grep -q '^--- PASS'`. wiki [[Checks yardstick]]: land on the yardsticks, never relax them.
**Parked:** M4b–M8 — yardsticks red by design until each milestone closes; no model-mode, replay or release work before M4 closes; never add fix items for designed reds (M6).
**Watch:** The "no tests to run" false green falsely closed M3a/M3b once — rung checks now require `--- PASS`; never tick a rung on an empty test set. Sessions keep using tools/oe-probe + tools/oe-mapshot, not hand-run sleep/curl. The registry's never-run "plan" checks are goal-1/archived entries — ignore them.
**Rulings:**
- The M6 yardstick failure is the designed red-until-closed gate for the open M6 milestone, covered by the existing unchecked M6 item — no separate fix item added (skip rule).
- No new `tool:` item: oe-probe/oe-mapshot already cover the repeated hand serve/page jobs; the fix is sessions using them, said in Watch above.
- No re-verify item for M6: the failing save-contract keys contradict no `- [x]` claim (M6 is unchecked; its yardstick was never green).
- `[devops] Release prep`'s check was weak (CHANGELOG-header grep alone passes while the README still lacks goal-2 coverage → false green); strengthened inline in PLAN.md to grep the README's feature coverage, noted in CHECKS.md. No fix item added: the unchecked `[ux]` item blocks new fix/re-verify/[ux] items this run.
- The registry's never-run "plan" checks (M1/M1a/M1b/M2a-headless/M7a/M8/tool-oe-probe gates) are goal-1/archived entries, not current plan items — no action, no items added for them.
- Project rulings live in PLAN.md § Rulings (PixiJS vendoring, getContext scoping, tag/release = human act, VERSION manifest, headless browser, goal-1 yardsticks) — all still hold, unchanged.
- ci.yml now also carries the guarded `sh checks/M3.sh` step (M3's closing session re-added its own; GOAL "Done means" wants the terrain check in CI) — the earlier "no other `checks/M*` steps" clause is superseded; each closing session re-adds its own, and the session closing M6 re-adds `sh checks/M6.sh`.
- The bare `go test -run …` rung checks (M4a/M4b/M4c/M5a/M5b) carried the recorded false-green trap (exit 0 on "no tests to run") — strengthened inline with `-v | grep -q '^--- PASS'` and noted in CHECKS.md; no fix item added (the unchecked `[ux]` items block them).
- No checks run this time: the only failing check (M6 yardstick) was recorded failing <1m ago with its output ("save does not cover memories/relations/source/hashes"); the 18 passes are recorded; the never-run entries are archived (above).
- The `[ux]` play after the M2–M3 group is due (M1/M2/M3 green) and stays at the head of the unchecked items; the ladder order below it (M4a…M7, release prep, M8) already holds dependency order — no reordering needed.
