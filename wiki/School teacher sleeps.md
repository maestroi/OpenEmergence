# School teacher sleeps

The teacher sleeps at home like the pupils (M3, our build: `internal/sim/school.go` `schoolGoer`, `shiftStep` in `internal/sim/shift.go`).

- **verified** (our build, `TestSchoolTeacherSleeps*`): at 22:00 the teacher walks to its own door (not the school's); asleep and rested at the school door at 02:40 it rises and walks home; asleep at home it stays asleep until 06:00; chosen as teacher in the morning it walks to the school; no home or a burning home sleeps where it stands; a save at 02:40 loads to the same `StateHash`.
- **verified** (our build, `TestSchoolOutcomes12/nights`): at 02:40 with a school, a sleeping teacher with a done, unburning home is within 6 squares of it on at least 95% of the nights seen (sleeping-only count: an awake teacher walking home is on its way, not sleeping away; position-only was 189/2846, 6.6%, with 185 awake walking home and 4 asleep away).
- **verified** (our build): `SchoolReach` 16 makes outcome3 fail (286/358, seed 2 taught 18/261 — its writer lived 17–20 squares from the school); escalation 1, `SchoolReach` 20, passes all seven subtests of `TestSchoolOutcomes12` (seed 2 taught 249/261). `TestTeacherChoice` still uses 30 as too far.
- **ruled out**: sending the teacher back to sleep at the school (DIRECTION: ruled out, also when mornings get tight); raising `SchoolReach` to 24 or a 05:00 rise — not tried, reach 20 passed first; changing a `TestSchoolOutcomes12` limit — none changed.

Related: [[School breakfast]], [[School suites check]]
