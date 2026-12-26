# Nature saves

Goal-8 M5: the rule `nature` is 1 in a new world and 0 in one from before it. **verified** (our build, commit 2141fdc): `TestNatureSaves` green; red before the flip (`a new world runs with nature 0, want 1`); negative control (`nature` dropped from `laterRules` on a /tmp copy) → `an old save loaded with nature 1, want 0` FAIL.

## What was done
- `rules.go`: `nature` Default 0 → 1 (the registry comment already promised it).
- `layout.go`: `laterRules` gains `"nature"` — `beforeRules` gives an old document (RulesFormat 1 without the entry) nature 0 now and in its god history; `isOff` keeps the old-world mark clean.
- `save.go`: `preChangeRuleDefaults` gains `{"nature", 0}` for pre-change documents.
- `rules/thriving.json` untouched (GOAL: nature is not in it — measured: applying it leaves nature at the loaded/default value).

## Measurements
- **verified** (our build): an organic stub world (seed 9, nature 1) reaches the save co-state — planting work in flight + winter roots + lying eggs — first at tick 11310 (day 78: winter of year 2, after the stone village's two henhouses finish ~day 47 and the roots were planted in winter day 60+); the window lasts 40+ ticks, enough for 5 save points 30 ticks apart. The co-state needs the organic world: a prepared world (manual stumps/henhouse) cannot `ReplaySave` — replay rebuilds from the seed and the manual state is not reproducible (theory from reading replay.go; the prepared-world legs in TestNatureForest/Planting never replay for this reason).
- **verified** (our build): `checks/G7town.sh` was RED with nature 1 (`seed 512 ends wooden camp`) — the yardstick pins the pre-nature economy; all its legs now play with a nature-0 rules file and it is PASS. Its old town-0 file `{"town": {"value": 0}}` was a silent no-op (wrong shape for `applyRulesFile`; measured: metrics identical with and without over 2000 ticks) — rewritten in the real `{"rules": [...]}` shape, so the town-0 leg is real now; outcome 6 stayed green.
- **verified** (our build): `checks/G7page.sh` was RED with nature 1 (seed-512 day-90 world now has 10 deaths and the top bar lost the tools line the check asserts) — its run got a nature-0 rules file, PASS.
- **verified** (our build): G4M5 (survivors 40, death-free), G4M8, G5M3, G6M10 pass with nature 1 unchanged. G3M4/G3M5 share port 8987 and collided in a parallel sweep — alone: G3M5 rc=0, G3M4 rc=0; G6T4ReplayExact rc=0; G5M4/G6M1/M6 failed only inside the 36-parallel sweep and pass alone. **G6M8 is red before this increment**: the goal-7-era commit ea30fa9 fails it too (`41 alive at 4320 ticks, want < 20`) — pre-existing, not a nature result; its run got a nature-0 file anyway so the world stays the goal-7-era one (41). Oddity recorded: pre-flip 831f718 with nature default 0 gave 47 alive where ea30fa9 and the current tree with nature 0 give 41 — the hash pins (TestYearsOffIsTheOldGame, nature 0) are green, so the hash leg says nature 0 is the old world; the run-leg oddity is for a later item if it matters.
- Old-world pins given nature 0 (DIRECTION ruling, never the product back): the `meadow` helper (hamlet family — 5 evolve tests), the `sized` helper (TestYearsOffIsTheOldGame's pre-goal-8 hash pins), TestVillageResources, the nature-0 legs of TestNatureForest/TestNatureHens (both had leaned on the old default), TestChoicesMatter and TestG7PageState (cmd).

## Ruled out
- Loading a save stripped of the rule with the default 1: `laterRules`/`preChangeRuleDefaults` hold it at 0 — measured by the test's first leg and the negative control.

Related: [[Nature forest]], [[Nature roots]], [[Nature hens]], [[M3 M4 M5 merged gate]] (the closed goal-4/5 pages — not this M5).
