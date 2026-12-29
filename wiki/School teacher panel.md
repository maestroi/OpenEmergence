# School teacher panel

M6 (this goal's PLAN): the teacher's panel names its pupils.

- **verified** (our build): `SchoolPupils(t)` in `internal/sim/school.go` returns the names, in villagers order, of children for whom `goesToSchool` holds, only when `t` is `SchoolTeacher()` and `teacherOn()` (a school stands); else nil. `TestSchoolPupilsOfTeacher` pins: a dead teacher, a burned school (Burn=1, Task ruin), the old teacher after another is chosen the next morning, and `school` 0 all give nil. Negative control on a `/tmp/opencode` copy with `SchoolPupils` forced to nil fails `sh checks/school-teacher-panel.sh` (rc 1, "SchoolPupils(teacher) = [], want [Tomas]").
- **verified** (our build): `/api/state` carries `teaches` (omitempty) via `SchoolPupils(i)` in `server.go`; `renderSel` shows `Teaches · Ana, Lio` right after `Job · teacher` (built like `Looks after ·`), only when non-empty, and `selKey` includes `v.teaches`. The list line `teachers 1 of 1` comes from `JobPlaces` unchanged. `TestSchoolTeacherPanel` drives the real `web/app.js` through `tools/oe-mapshot`.
- **verified** (our build): in `Focus`, a `shift.Do` "teacher" at `tick%DayTicks >= schoolMorningEnd` (72, noon) gets `teacher: helping with the harvest, food for N days in store`; before noon the teaching line stays, and the older focus tests pass. `Gives` for a school counts `goesToSchool` children: `1 pupil learns here in the morning.`, `N pupils …`, `No pupils now.`
- `sh checks/school-teacher-panel.sh` → `school-teacher-panel: PASS` (`--- PASS: TestSchoolPupilsOfTeacher`, `--- PASS: TestSchoolTeacherPanel`); `./verify.sh` → `verify: OK`.

Related: [[School lesson panel]], [[Focus line]].
