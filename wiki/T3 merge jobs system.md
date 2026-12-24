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

## Guard fix: the desktop admin panel opens on load (2026-12-24)

The loop guard kept T3-1 open: `checks/G5M2b.sh` (goal-5 ground truth, not
editable) failed — it waits for `#admin-world-controls #admin-add-food`
**visible** on a 1200x800 page with no clicks. Main's top bar hides `#admin`
behind the Admin toggle (`body:not(.admin-open) #admin{display:none}`);
before the merge `#admin` was a permanent desktop sidebar, so the probe
passed. Pre-merge CSS: `#adminToggle{display:none}`, `#admin{flex:0 0 280px}`
(verified in `git show 47a3823^:web/index.html`).

Fix: the inline admin script opens the panel on load when
`document.documentElement.clientWidth >= 700` (app.js's own phone line, so
the headless shim without matchMedia works); the toggle still closes it and
phone keeps it closed (the fixed overlay must not cover the map by default).
The World controls sit below the fold inside the scrollable panel (button at
y≈1809 in a 900px viewport — measured); playwright's `visible` is a
non-empty bounding box and its click scrolls into view, so that is fine —
the Go test asserts playwright's own rule, not elementFromPoint.
**verified** (our build): `TestG6T3DesktopAdminWorldControlsOpenOnLoad`
(desktop 88x32 open / phone 0x0 closed; red on the merged tree at 0x0),
`sh checks/G5M2b.sh` → `G5M2b.sh: PASS (all checks)`; phone/pause Go tests +
`checks/ux-phone-savenote.sh` re-run green. T3 item 3 ("controls sit behind
the Admin button") is not contradicted: the toggle is main's and still works;
open-by-default is desktop load state only.

## Version

Post-merge VERSION is main's 0.5.4 with its pins consistent (M7.sh, G3M8.sh,
m7_version_test.go all say 0.5.4; CHANGELOG has the section). M10 bumps to
0.6.0 later (PLAN §Rulings).