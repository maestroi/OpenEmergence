# Hunger beside a full store

A villager on a walk started below the day's eat line (60) climbed past
hunger 90 with empty hands while the store held ~13 days of food — seen
live on `serve --load` of day 180 seed 1 (Krino 91-98, `move_to`, carry 0).

- **our build**: `shiftStep` now turns an empty-handed routine walk
  round for a store meal when `hunger + hunger_per_tick*ticksToStore >=
  HealthHungerAt-1` (exact path; the walk-setting tick also climbs
  hunger, so arrival is hunger+d+1), gated on `schoolOn`, non-empty
  store, no food carried, and excluding school-morning participants
  and archive walks. Children fire at any hunger at or above
  `eat_relief`; grown-ups only at hunger 80+ (the day's 60-line already
  owns them). Pinned by `TestSchoolHungerRoutineWalkInterrupted`
  (hunger 50, 34-38 ticks from the store) and
  `TestSchoolHungerWellFedWalkKeepsGoing`; live leg
  `checks/school-hunger.sh` polls day-180 seed 1 for 288 ticks.
- **ruled out**: the hungry gate at 60 already fired for idle and
  walking villagers — the gap was a walk that started below the eat
  line and needed a long store walk. A broader gate (everyone, hunger
  50) broke `TestShiftRunReplays`/`TestG7PageState`; exempting meal
  walks from the crop-search replan in `layout.go` broke
  `TestSchoolOutcomes12/outcome3` on seed 12 (14/29 grown, want at
  least half) — both reverted. School-participant and sleeper wake
  paths were left to the follow-up items; `school` 0 hashes are
  unchanged (`TestSchoolOffIsTheOldGame`).

Related: [[School breakfast]]
