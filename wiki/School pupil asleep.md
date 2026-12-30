# School pupil asleep

A pupil must not sleep through the morning lesson (08:00-12:00) (our build: `shiftStep` in `internal/sim/shift.go`).

- **verified** (our build, live `serve --load` of the day-180 seed-1 save, before the fix): pupils on the school's door row (23,42)-(26,42) had action `sleep` from tod 62, energies 14-17 rising +3/tick, and stayed asleep until energy 70 (e.g. Ntelu asleep tod 83-96 after a meal round trip drained her to energy 10 on arrival at the door). Cause: the low-energy branch (`Energy < energy_routine_at` = 15) slept where it stood, and the sleeping block kept a sleeper asleep until `napUntil` = 70.
- **verified** (our build, `TestSchoolPupilAsleepAtSchool`): a pupil asleep at the door wakes at 08:00 (energy 34) and stands `school`; a tired pupil at the door (energy 10) stands instead of sleeping; a pupil asleep at home rises at 08:00 and walks to school; rest before 08:00 is still allowed; the teacher woken at the door does `teach`. Red before the fix: `a pupil asleep at the school's door stayed asleep at 10:00`.
- **verified** (our build, `checks/school-pupil-asleep.sh`): live leg polls 288 ticks from tick 25980 at 16x (through the next morning) and fails on any `is_child` villager with a `school` lesson and action `sleep` at tod 48-71, with a non-vacuous window guard.
- **verified** (our build, `checks/school-fresh-day200.sh`): fresh seed 42, default rules, to tick 28800, served paused, then a full day at 16x to tick 28944 (43 polls); same tod 48-71 pupil-`sleep` failure plus the non-vacuous guard, hunger out of scope. Negative controls: widening the window to tod 0 failed on night sleepers; an impossible pupil predicate failed the saw-window guard.
- **ruled out**: sleeping at the school overnight (DIRECTION ruling, M3); the meal itself (breakfast/hunger fixes already send hungry participants to eat and back — the energy drain on the return walk is what triggered the sleep).

Related: [[School teacher sleeps]], [[School breakfast]], [[Hunger beside a full store]]
