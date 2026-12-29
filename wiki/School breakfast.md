# School breakfast

Who would pass hunger 90 before noon eats before school (M2, our build: `internal/sim/school.go` `schoolBreakfast`).

- **verified** (our build, `TestSchoolBreakfastPredicate`): breakfast is true exactly when `schoolOpen()`, `schoolMorningParticipant(i)` and `Hunger + hunger_per_tick*(schoolMorningEnd - tick%DayTicks) > HealthHungerAt`; hunger 54 at 06:00 is false (reaches only 90), 55 is true.
- **verified** (our build, `TestSchoolBreakfastPupilEatsThenSchool` / `TestSchoolBreakfastTeacherEatsThenTeaches`): a participant with hunger 80 at 06:00 beside its home walks to the storehouse with goal `meal`, eats, then stands at the school door for at least 12 ticks with hunger never above 90.
- **verified** (our build, `TestSchoolBreakfastWhenSchoolClosedStillEats`): with under two days of food or a building burning, a hungry child still finds its meal (the meal line now also allows `!schoolOpen()`).
- **verified** (our build, `TestSchoolBreakfastClosedSchoolAtReliefEats`): `schoolBreakfast` no longer requires `schoolOpen()` — a participant at `eat_relief` (hunger 55 at 06:00, projection 91) with a short reserve is sent for a meal at 56, before the day's eat line 60 (red before the fix: meal walk started at hunger 60), and eats with hunger never above 90; `shiftStep` keeps the `meal` walk (the morning drop is `goal != "meal"` and fires only while `schoolOpen()`).
- **verified** (our build, `TestSchoolOutcomes12/breakfast`): at 10:00 with the school open, at least one pupil with Action `school` and at most 2% of them above hunger 90, over seeds 1–12, 400 days. Whole `TestSchoolOutcomes12` passes with no limit changed, so no 05:00 rise was needed.
- **ruled out**: carrying food to school — nobody carries food to school; lessons stay 8:00–12:00 (the meal is eaten at the storehouse, then the existing walk to school runs).

Related: [[School suites check]]
