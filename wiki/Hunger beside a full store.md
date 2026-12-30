# Hunger beside a full store

A villager on a walk started below the day's eat line (60) climbed past
hunger 90 with empty hands while the store held ~13 days of food — seen
live on `serve --load` of day 180 seed 1 (Krino 91-98, `move_to`, carry 0).

- **our build**: `shiftStep` turns an empty-handed walk round for a
  store meal when `hunger + hunger_per_tick*ticksToStore >=
  HealthHungerAt-1` (exact path; the walk-setting tick also climbs
  hunger, so arrival is hunger+d+1), gated on `schoolOn`, non-empty
  store and no food carried. The floor lives in
  `wouldPassHungerLine`: children at `eat_relief`, grown-ups at 80.
  The projection also turns school and archive walks, and a writer at
  the archive's door turns once it passes (a book takes
  `writing_work` ticks — **verified**, our build: live Vpisi 91-97
  beside a full store on day 180 seed 1 before this yield; and a
  pupil at the door once its two counted hours are in eats when noon
  plus the store walk would pass 90, `schoolBreakfast`). The same
  projection wakes sleepers (not only at `wakeToEatAt`) and sends an
  idle child for a meal. Pinned by `TestSchoolHunger*` (routine walk,
  grown-up 80/79, at-door, sleeping at door, sleeper, archive writer,
  school walk, well-fed); live leg `checks/school-hunger.sh` polls
  day-180 seed 1 for 288 ticks and fails if no poll sees
  `.village.food_days >= 2`.
- **ruled out**: the hungry gate at 60 already fired for idle and
  walking villagers — the gap was a walk that started below the eat
  line and needed a long store walk. A broader gate (everyone, hunger
  50) broke `TestShiftRunReplays`/`TestG7PageState`; exempting meal
  walks from the crop-search replan in `layout.go` broke
  `TestSchoolOutcomes12/outcome3` on seed 12 (14/29 grown, want at
  least half) — both reverted. An idle clause for grown-ups too
  delayed seed 12's first writer past day 200 (day 243) — child-only
  passes `TestSchoolOutcomes12`. `school` 0 hashes are unchanged
  (`TestSchoolOffIsTheOldGame`).

Related: [[School breakfast]]
