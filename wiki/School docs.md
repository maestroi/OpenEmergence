# School docs

M9 (docs only, no version bump or release): README, ARCHITECTURE,
CHANGELOG and TRY-IT describe the school as built.

- **verified** (our build): `sh checks/school-docs.sh` → PASS; its
  negative control on a `/tmp/opencode` copy with `school_wood` 24→25
  fails with "the chapter does not carry 'school_wood' with the
  default 24". The chapter's nine defaults come from
  `openemergence rules` (99 rules ship; nine `school*` rows).
- **verified** (our build, live `serve --load` of seed 1 at 14400
  ticks): `/api/discoveries` is `found: 3, possible: 11` — House day
  3, Farm plot day 9, Well day 90 — so the README Discoveries example
  is `3 of 11`, not the stale `8 of 9`. Worlds with `care` 0 / pre-rule
  saves stay of 10 (see [[School discovery]]).
- **verified** (our build): `sh checks/school-tryit-day180.sh` → PASS
  after the TRY-IT rewrite (step 2: 14 lines, step 4 Tsipu/Lzolu at
  25980). TRY-IT keeps `7 alive · 13 died out` (day-400, played with
  `life_days` 120, `child_days` 12, `spread_day` 0 and `own_plans` 0 —
  the pins of the deleted `checks/before-land.json` that still exist)
  and no `9 alive · 11 died out`.
- **verified** (our build): `./verify.sh` → `verify: OK`.
- **verified** (our build, live seed 1 at 25980 ticks): `/api/state`
  `.village.jobs` is farmer … toolmaker, then `{"job":"teacher","at":1,"of":1}`
  last — teacher is appended last in `placesOf` (`internal/sim/sizes.go:199`)
  and `web/app.js:398` renders one `At work:` comma line, so README.md and
  TRY-IT.md now say `teachers 1 of 1` is last, not first/below the others;
  `checks/school-docs.sh` guards that wording.

Related: [[School discovery]], [[School lesson panel]], [[School teacher panel]], [[School page check]]
