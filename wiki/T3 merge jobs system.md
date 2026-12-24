# T3 merge — main's jobs system into the goal-6 branch

T3 item 1 (2026-12-24): `git merge origin/main` (e3d7a01 — PR 12-14: the
shifts/households jobs core, `rules/thriving.json`, the goal-6 review and
proposal docs) into the goal-6 branch, merge commit 47a3823. Not a PR merge
(§Rulings: merges are human acts; this is a local merge the loop directed).

## Conflict resolutions (verified in the merge commit)

- **README.md** — the rule count: the merged registry is the union of both
  sides, 24 rules (the branch added hunger_per_tick/berry_regrow_ticks/
  harvest_food/starting_stock; main added catch_fish + the seven shifts rules;
  harvest_food was added by both and the auto-merge duplicated it — deduped).
- **internal/sim/engine.go** — one comment hunk (harvest_food line); the
  branch's comment kept, behaviour identical.
- **web/index.html** — main's page structure wins (resource top bar
  `#village-panel`, tabbed inspector `#village-shell` > `#panel` with
  Feed/Villagers/Villager tabs, `#events` chat box); the goal keeps its focus
  line and short list line because `web/app.js` renders them into that
  structure (`v.focus.full` into `#sel`, `v.focus.short` into the row — the
  merged app.js kept both the branch's focus spans and main's job span). The
  row grid keeps the branch's six columns (portrait, name, job, doing, focus,
  bars) with main's `cursor:pointer`; main's 5-column grid cannot hold the
  six-element row.

## Merge repairs the auto-merge needed (verified by build + suites)

- `internal/sim/shift.go` read the `regrowEvery` field the branch replaced
  with the `berry_regrow_ticks` rule → `w.BushRegrowEvery()`.
- `shift_test.go` used main's `StorehouseFood` constant → the branch's
  `StartingStock` (both 20).

## Goldens re-recorded in the same increment (T3 item 5)

- `internal/llm/tick_hash_test.go` — main's v0.5.2-era state hashes (seed 1-3
  @1440) re-recorded to the merged engine's (d5416804…/71ec1256…/11864a99…);
  the new trajectories verified healthy first: 20/20 alive, 0 deaths, 0
  births on all three seeds (our build, 1440 ticks stub).
- `shift_test.go TestShiftRules` — harvest_food 2 → 3 (`rules/thriving.json`'s
  documented value; the M3-pre default).
- `g5_m3b_rules_file_test.go TestRulesFileReplays` — main's "change" value
  eat_relief 50 is the M3-pre default now; see [[Replay parity limit]] below
  for why 70 stands in.

## Guard fix reverted: the admin panel starts CLOSED on desktop and phone (2026-12-24, TICKETS T3 item 6)

The same-day guard fix (open `#admin` on load at >=700px so `checks/G5M2b.sh`
passed without clicks) is **reverted** by the births+admin item: TICKETS T3's
reporter note ("the page starts with the admin panel CLOSED on the desktop and
on the phone, as on main") outranks the loop's guard fix — the web-UI ticket
wins. `web/index.html` no longer calls `showAdmin(true)` on load; G5M2b clicks
the Admin button `#adminToggle` first, as a person does, then waits for
`#admin-world-controls #admin-add-food` (green: "browser clicks: food 20->40
… rain true, 7 admin: lines"). The old driver fact still stands and is reused:
playwright's `visible` is a non-empty bounding box and its click scrolls into
view (the World controls sit below the fold in the scrollable panel).
**verified** (our build): `TestG6T3AdminPanelStartsClosedAndOpensOnAdminClick`
(desktop closed 0x0 on load → Admin click opens 88x32; phone closed; red seen
before the revert: `before.open=true`), `sh checks/G5M2b.sh` PASS; CHECKS.md
M2b bullet updated in the same increment. The phone/pause Go tests
(`TestG6FixPhoneControlsHitTestThemselves`, `TestFixPanelControlsStayPut`)
pass unchanged on the merged tree.

## Births stop at the population limit (T3 item 4, 2026-12-24)

Main's engine gates births at `PopulationCap` 60 in `dayTurnVillage`
(`internal/sim/village.go`): `if w.Survivors() >= PopulationCap { return }` —
a full village has no births; old age is not part of goal 6 (GOAL outcome 6,
sixth-review ruling). `TestG6T3FullVillageHasNoBirths`
(`internal/sim/g6t3_births_test.go`) pins it on a prepared full village
(qualifying couple, house with a free bed, food above the rule): 60 survivors
→ 0 births, no `birth` feed line; the below-cap control (59) births exactly 1
at the same day turn. **verified** (our build): red seen by disabling the
gate (`a full village birthed: population 61`), green after restore.

## Version

Post-merge VERSION is main's 0.5.4 with its pins consistent (M7.sh, G3M8.sh,
m7_version_test.go all say 0.5.4; CHANGELOG has the section). M10 bumps to
0.6.0 later (PLAN §Rulings).
## The hauler leg (2026-12-24, T3b guard fix)

- **verified** (our build + goal-4 GOAL): main's `ShiftJobs` shipped six jobs
  (farmer, forager, fisher, woodcutter, quarrier, builder) — no hauler — so
  under the T3a thriving defaults (`shifts` 1) nobody held the GOAL "Jobs"
  hauler on any day and `checks/G4M2.sh`'s hauler clause was red. Measured:
  the clause was already red at T3b's base (29513ef, state `bbb7e7633cb031ba`,
  hauler 0 on all 30 days) — the loop's "passed before this item" record
  predates T3a, not T3b.
- Fix: `hauler` joins `ShiftJobs` with a real leg (`haulWork`, shift.go —
  carries the open site's materials from the storehouse, deposits and forages
  otherwise), stub want + prompt/jobLines/handsFor in `llm/choose.go`.
  `TestG6T3HaulerHeldInDefaultWorld` (cmd) red→green; goldens re-recorded in
  the same increment: tick hashes (seeds 1-3 @1440 → 27/26/24 alive, 0 deaths,
  births, house by day 20 — `.git/openloop-evidence/hauler-seeds123.txt`) and
  CHECKS.md T1 count 31→32 (0 deaths, 6 births, food min 97).
- **verified**: G4M2, G4M1 (47 >= 15), G3M5, G4M6, T1, verify.sh all green at
  eff2037.
