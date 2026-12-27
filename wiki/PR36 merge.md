# PR36 merge — main's PR #31-#36 into the goal-9 branch

Done-gate regression (2026-12-27): `git merge-base --is-ancestor origin/main
HEAD && ./verify.sh` was red — origin/main had advanced 23 commits past the
branch point d86e0ba (PR #31 small-faults, #32 tidy-village, #33
village-scenery, #34 model-options, #35 your-person, #36 conversations;
e890afb). Same class as [[PR24 tune merge]]: a local `git merge origin/main`
the gate demands (LESSONS: never a PR merge), merge commit 6c65880 +
5ac7ba0 (the ARCHITECTURE rule count).

## Conflict resolutions (verified in the merge commit)

- **verified**: 11 files conflicted; the Go ones are unions — rules.go,
  save.go, sim.go, layout.go carry both sides: main's `tidy`/`crop_cost` join
  the thirteen fire rules (registry counts 76; README and ARCHITECTURE
  corrected), `laterRules` and `preChangeRuleDefaults` carry `disasters` and
  `tidy` together, the Villager struct and save/load carry fights/bucket/
  poured/knows/wellBuilt and fieldWalk together, StateHash gates hashFire and
  hashTidy side by side.
- **verified**: the old-world pins set both new rules to 0
  (TestFireOffIsTheOldGame, TestPeopleOffIsTheOldGame, layout_proof_test,
  tick_hash_test, G8page.sh's rules file — main's 653d877 already plays that
  village without tidy). TestFireOffIsTheOldGame's pins pass unchanged with
  `tidy` 0 added: the pre-fire world is identical on the merged tree, so both
  sides' changes are properly gated.
- **verified**: web/app.js — goal-9 fire drawing kept (fireL/fireSprites/
  fireTex, `b.burning` smoke/flames, `!b.ruin` checks); main's scenery.js wins
  the names and animation (hover/selection names replace the always-on dedup
  labels — main's 8b72d50; scenery.animate replaces the inline ripple
  animation). The auto-merge had already dropped HEAD's `const names = []`
  (main deleted it), so HEAD's label block could not have stayed.
- **verified**: README keeps both chapters (`## Fire and the well` after
  `## No two people alike` — G9docs' order check — then `## A tidy village`);
  CHANGELOG folds main's conversations/my-person/tidy entries into
  `## 0.11.0` (no `## Unreleased` left; the v0.11.0 tag ships from the merged
  tree, so the notes say what the release carries).

## Goldens re-recorded (verified)

- **verified**: TestLivesChangeNothing's four default-rule pins (main's
  bfa55ef, before fires) re-recorded on the merged tree: seeds 1/2/3/512 day
  130 → 59/56/59/45 alive, 26/30/24/21 deaths, 4/3/2/1 fires (our build,
  scratch-test measured healthy before re-recording, then deleted). The
  save-0.8.0/0.9.0 pins pass unchanged — old loads get disasters 0 + tidy 0
  and their hashes hold.

## Gate (verified)

- **verified**: `./verify.sh` → `verify: OK` RC=0 (cmd 254.9s, sim 169.5s);
  `git merge-base --is-ancestor origin/main HEAD` → 0; gate
  `plan T3 Merge mains jobs system into the branch T3 items 1 an` →
  `gate: every acceptance check passes`; root ./openemergence rebuilt →
  0.11.0 (LESSONS stale-binary).
