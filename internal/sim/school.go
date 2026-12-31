package sim

import "slices"

// The rule `school`: children learn to write slowly at home instead of
// knowing it for free from a parent. It counts only while `writing` and
// `care` do; with `school` 0 the old free inheritance (childWriting) is back
// and nothing here runs, so the state hash keeps its old value.
//
// The home half: an older child (the second half of childhood) with a
// parent or an old grandparent who can write gains one home-equivalent day
// at each midnight turn, and can write after `school_home_days` of them.
// The count is kept in `writeDays`, in days at home, so a school morning
// can add `school_morning_days` of them. The idea of writing also stops
// waiting for ever: `school_idea_days` after the first workshop was
// finished, the cleverest grown-up thinks of it anyway.
//
// Part 2 is the school at work: a 4x3 building the village wants once its
// archive stands, somebody can write and `school_children` children live;
// a teacher job (one place, only to somebody who can write) who teaches
// from 8:00 to 12:00; and older children who count a morning when they
// and the teacher both stood at the school's door for two hours or more.
// A morning first teaches writing (`school_morning_days` home days), then
// the job the child likes best that the teacher knows well or the archive
// has a book about, else the teacher's best job — twice what a day beside
// a parent teaches, never past level 2. With less than two days of food in
// store, or while a building burns, nobody goes.

func (w *World) schoolOn() bool { return w.ruleAt(ruleSchool) > 0 && w.writingOn() && w.careOn() }

// olderChild reports whether villager j is a child in the second half of its
// childhood — the age home learning starts at.
func (w *World) olderChild(j int) bool {
	v := &w.villagers[j]
	return !v.Dead && v.IsChild && !w.Small(j)
}

// schoolGoer reports whether villager j goes to school in the morning:
// an older child, or a living grown-up who chose to be the teacher.
// It is who sleeps at home overnight like everybody else.
func (w *World) schoolGoer(i int) bool {
	if w.olderChild(i) {
		return true
	}
	v := &w.villagers[i]
	return !v.Dead && !v.IsChild && v.wasTeacher
}

// homeTeacher is who teaches older child c to write at home: an old
// grandparent who can write, else a parent who can write. -1 when nobody
// who can write is close enough.
func (w *World) homeTeacher(c int) int {
	for i := range w.villagers {
		if v := &w.villagers[i]; !v.Dead && !v.IsChild && v.CanWrite && w.Old(i) && w.grandparent(i, c) {
			return i
		}
	}
	for _, p := range w.villagers[c].shift.Parents {
		if p > 0 && !w.villagers[p-1].Dead && w.villagers[p-1].CanWrite {
			return p - 1
		}
	}
	return -1
}

// HomeTeacher is homeTeacher for whoever watches: the name of the person
// teaching child i at home, how many days it has learned and how many it
// needs. ok is false when the child is not learning at home — a small child,
// a child who can already write, or no parent or old grandparent who can
// write.
func (w *World) HomeTeacher(i int) (name string, days, need int, ok bool) {
	if !w.schoolOn() || !w.olderChild(i) || w.villagers[i].CanWrite {
		return "", 0, 0, false
	}
	t := w.homeTeacher(i)
	if t < 0 {
		return "", 0, 0, false
	}
	return w.villagers[t].Name, w.villagers[i].writeDays, w.Rule("school_home_days"), true
}

// homeWriting is the midnight turn with the rule on: an older child beside a
// parent or an old grandparent who can write learns one more day. At
// `school_home_days` it can write, and the feed says so. Children taught
// at school that morning (taught) do not also gain a home day.
func (w *World) homeWriting(taught map[int]bool) {
	if !w.schoolOn() {
		return
	}
	for j := range w.villagers {
		c := &w.villagers[j]
		if c.Dead || !c.IsChild || c.CanWrite || !w.olderChild(j) || taught[j] {
			continue
		}
		t := w.homeTeacher(j)
		if t < 0 {
			continue
		}
		c.writeDays++
		if c.writeDays >= w.Rule("school_home_days") {
			c.CanWrite = true
			w.say("%s learned to write from %s.", c.Name, w.villagers[t].Name)
		}
	}
}

// The school morning, in ticks of the day: 8:00 to 12:00. One tick is ten
// minutes, so a counted morning needs two hours — 12 ticks — at the door.
const (
	schoolEarlyStart   = 24 // breakfast from 04:00 (schoolEarly)
	schoolWalkStart    = 36 // pupils walk from the morning choice; presence counts from 8:00
	schoolPupilWalk    = 36 // pupils walk from home at 06:00, like the morning choice
	schoolMorningStart = 48
	schoolMorningEnd   = 72
	schoolMinTicks     = 12
)

// SchoolReach is how far, in squares, the built-in brain accepts a
// writer from the school's door before it will take the teacher's job.
const SchoolReach = 20

// school is the index of the finished, usable school, ok false when none.
func (w *World) school() (bi int, ok bool) {
	for i, b := range w.buildings {
		if b.Kind == "school" && usable(b) {
			return i, true
		}
	}
	return -1, false
}

// School stands whether a finished, usable school stands.
func (w *World) School() bool { _, ok := w.school(); return ok }

// wantsSchool reports whether the village wants a school now: the rule on,
// an archive standing, somebody living who can write, `school_children`
// living children, and no school standing or begun. A burned school is a
// ruin, so the village wants it again.
func (w *World) wantsSchool() bool {
	if !w.schoolOn() {
		return false
	}
	if _, ok := w.archive(); !ok {
		return false
	}
	if !w.anyCanWrite() {
		return false
	}
	children := 0
	for _, v := range w.villagers {
		if !v.Dead && v.IsChild {
			children++
		}
	}
	if children < w.Rule("school_children") {
		return false
	}
	for _, b := range w.buildings {
		if b.Kind == "school" && b.Task != "ruin" {
			return false
		}
	}
	return true
}

// teacherOn reports whether the teacher job is on offer: the rule on and a
// school standing.
func (w *World) teacherOn() bool {
	if !w.schoolOn() {
		return false
	}
	_, ok := w.school()
	return ok
}

// schoolOpen reports whether school goes on this morning: a school stands,
// the store holds two days of food or more, and no building burns. It is
// settled once a tick: presence asks it for every villager, and a rule
// edit counts from the next tick in any case.
func (w *World) schoolOpen() bool {
	if w.openTick == w.tick {
		return w.openMemo
	}
	w.openTick, w.openMemo = w.tick, w.teacherOn() && !w.short() && w.fire == nil
	return w.openMemo
}

// SchoolOpen is schoolOpen for whoever watches.
func (w *World) SchoolOpen() bool { return w.schoolOpen() }

// Short reports whether the food reserve holds under two days.
func (w *World) Short() bool { return w.short() }

// TeacherTaught reports whether the teacher stood at the school's door
// for two hours or more this morning, and whether everybody who taught
// today can write. Call it after the morning, before midnight resets
// the door ticks.
func (w *World) TeacherTaught() (taught, allCanWrite bool) {
	allCanWrite = true
	for _, v := range w.villagers {
		if v.Dead || v.IsChild || !v.wasTeacher {
			continue
		}
		if !v.CanWrite {
			allCanWrite = false
		}
		if v.CanWrite && v.atSchoolTicks >= schoolMinTicks {
			taught = true
		}
	}
	return taught, allCanWrite
}

// pupils is how many older children live — the school's pupils.
// Settled once per tick and childhood length: nobody grows up,
// dies or is born inside a tick (households and the day turn run
// at midnight, after the shift steps that ask), and a rule edit
// that moves the childhood length changes the key.
func (w *World) pupils() int {
	if w.pupilsTick == w.tick && w.pupilsDays == w.childDays() {
		return w.pupilsMemo
	}
	n := 0
	for j := range w.villagers {
		if w.olderChild(j) {
			n++
		}
	}
	w.pupilsTick, w.pupilsDays, w.pupilsMemo = w.tick, w.childDays(), n
	return n
}

// Pupils is pupils for whoever watches.
func (w *World) Pupils() int { return w.pupils() }

// SchoolMornings is how many mornings child i has counted at school.
func (w *World) SchoolMornings(i int) int { return w.villagers[i].schoolMornings }

// SchoolTeacher is the villager teaching today (it chose teacher this
// morning), ok false when nobody is.
func (w *World) SchoolTeacher() (int, bool) {
	for i, v := range w.villagers {
		if !v.Dead && !v.IsChild && v.wasTeacher {
			return i, true
		}
	}
	return -1, false
}

// SchoolPupils names, in villagers order, the children who go to
// school — for today's teacher only, and only while a school stands.
// It only reads the world.
func (w *World) SchoolPupils(t int) []string {
	teacher, teaching := w.SchoolTeacher()
	if !teaching || t != teacher || !w.teacherOn() {
		return nil
	}
	var out []string
	for i := range w.villagers {
		if w.goesToSchool(i) {
			out = append(out, w.villagers[i].Name)
		}
	}
	return out
}

// goesToSchool reports whether child i goes to school: the teacher job
// is on offer (a school stands, with the rule on), i is an older child,
// and it has either counted a morning or is at the door today.
func (w *World) goesToSchool(i int) bool {
	if !w.teacherOn() || !w.olderChild(i) {
		return false
	}
	v := &w.villagers[i]
	return v.schoolMornings > 0 || v.atSchoolTicks > 0
}

// SchoolLesson is how far child i is at school, for whoever watches:
// days of need, and, for a child that can write, the job it is learning.
// ok is goesToSchool. days is the larger of the mornings counted and
// the home days converted back from writeDays (a morning already counts
// in writeDays, so they are not added), never need-1 or more while the
// child cannot write. It only reads the world.
func (w *World) SchoolLesson(i int) (days, need int, learns string, ok bool) {
	if !w.goesToSchool(i) {
		return 0, 0, "", false
	}
	need = w.Rule("school_mornings")
	days = max(w.villagers[i].schoolMornings, w.villagers[i].writeDays/w.Rule("school_morning_days"))
	if !w.villagers[i].CanWrite && days > need-1 {
		days = need - 1
	}
	if w.villagers[i].CanWrite {
		if t, teaching := w.SchoolTeacher(); teaching {
			learns = ShiftJobs[w.schoolSubject(i, t)]
		}
	}
	return days, need, learns, true
}

// atSchoolDoor reports whether (x,y) is in front of the school: its door
// is the row south of the footprint.
func (b *Building) atSchoolDoor(x, y int) bool {
	fw, fh := b.Span()
	return y == b.Y+fh && x >= b.X && x < b.X+fw
}

// atSchoolNow reports whether villager i stands at the school's door.
func (w *World) atSchoolNow(i int) bool {
	bi, ok := w.school()
	return ok && w.buildings[bi].atSchoolDoor(w.villagers[i].X, w.villagers[i].Y)
}

// goSchoolDoor walks villager i to the school's door when it is not there
// already; it reports whether it stands at the door now. Starting a walk
// is not standing there, as with the archive.
func (w *World) goSchoolDoor(i int) bool {
	bi, ok := w.school()
	if !ok {
		return false
	}
	b := w.buildings[bi]
	if b.atSchoolDoor(w.villagers[i].X, w.villagers[i].Y) {
		return true
	}
	fw, fh := b.Span()
	w.walkTo(i, b.X+i%fw, b.Y+fh, "school")
	return false
}

// schoolBreakfast reports whether participant i would pass the health
// hunger line before noon and so eats first: with hunger climbing
// `hunger_per_tick` a tick, it loses health before noon exactly when
// Hunger + hunger_per_tick*(schoolMorningEnd - tick of the day) >
// HealthHungerAt. Hunger and the ticks left rise and fall together, so
// the sum does not change while time passes — nobody turns round
// halfway — and a meal drops hunger, so it is false afterwards.
// A participant already at the door also eats when it would arrive
// above the line on a store walk started at noon (hunger at noon plus
// the walk to the store): waiting for noon and then walking there
// climbs past 90 on the way, as seen live on day 180 seed 1.
// It does not ask whether the school is open: with a short reserve or a
// fire, a participant at eat_relief whose hunger would pass 90 before
// noon is still sent for a meal (and keeps the walk — shiftStep drops
// nothing while the school is closed); when the school is open it goes
// back to the door afterwards, and when it is closed it helps like
// everybody else.
func (w *World) schoolBreakfast(i int) bool {
	if !w.schoolMorningParticipant(i) {
		return false
	}
	v := &w.villagers[i]
	left := schoolMorningEnd - w.tick%DayTicks
	if v.Hunger+w.ruleAt(ruleHungerTick)*left > HealthHungerAt {
		return true
	}
	if w.atSchoolNow(i) && (v.atSchoolTicks >= schoolMinTicks || left <= 12) {
		// The morning is already counted, or noon is too near for
		// a counted morning to survive a meal walk, so leaving
		// loses nothing; earlier, stay for the two hours.
		if d, ok := w.ticksToStore(i); ok && v.Hunger+w.ruleAt(ruleHungerTick)*(left+d) >= HealthHungerAt-1 {
			return true
		}
	}
	return false
}

// schoolMorningParticipant reports whether i is teaching or attending
// school this morning: the teacher, or an older child, while the morning
// walk is under way. It does not look at whether school is open (a short
// reserve mid-morning must not send the teacher for a meal and back), but
// a school must stand: in a world without one, nobody is a participant.
func (w *World) schoolMorningParticipant(i int) bool {
	tod := w.tick % DayTicks
	if tod < schoolWalkStart || tod >= schoolMorningEnd || !w.teacherOn() {
		return false
	}
	v := &w.villagers[i]
	if v.IsChild {
		return w.olderChild(i)
	}
	return v.wasTeacher
}

// schoolEarly reports whether i has breakfast before the 06:00 walk: an
// older child, or a grown-up who can write and so may be asked to teach.
// Everybody sleeps at home (rule go_home), often far from the store, and a
// breakfast after 06:00 ends the walk to school too late for the morning to
// count. Somebody tired sleeps on.
func (w *World) schoolEarly(i int) bool {
	tod := w.tick % DayTicks
	if tod < schoolEarlyStart || tod >= schoolWalkStart || !w.goHomeOn() || !w.schoolOpen() {
		return false
	}
	v := &w.villagers[i]
	if v.Sleeping && v.Energy < napUntil || v.Energy < 50 {
		return false
	}
	return w.olderChild(i) || !v.IsChild && v.CanWrite && w.pupils() > 0
}

// earlyBreakfast reports whether i, up before 06:00 for school, needs a meal
// to last until noon.
func (w *World) earlyBreakfast(i int) bool {
	v := &w.villagers[i]
	return w.schoolEarly(i) && v.Hunger >= w.ruleAt(ruleEatRelief) &&
		v.Hunger+w.ruleAt(ruleHungerTick)*(schoolMorningEnd-w.tick%DayTicks) > HealthHungerAt
}

// farFromHome reports whether villager i stands more than two squares
// from its home's door (the `near` goHome uses), so a pupil who fell
// asleep away from home is on its way home, not already home.
func (w *World) farFromHome(i int) bool {
	v := &w.villagers[i]
	if v.Home < 0 || v.Home >= len(w.buildings) || !usable(w.buildings[v.Home]) {
		return false
	}
	b := w.buildings[v.Home]
	_, fh := b.Span()
	return abs(v.X-(b.X+i%2))+abs(v.Y-(b.Y+fh)) > 2
}

// schoolAtOrWalking reports whether i is at the school's door or on the
// walk to it in a school morning (from the 06:00 walk to noon),
// as opposed to merely being a pupil or yesterday's teacher. Eating
// counts as neither: a meal is a meal.
func (w *World) schoolAtOrWalking(i int) bool {
	tod := w.tick % DayTicks
	if !w.teacherOn() || tod < schoolPupilWalk || tod >= schoolMorningEnd {
		return false
	}
	v := &w.villagers[i]
	if v.Action == "eat" || v.shift.Goal == "meal" {
		return false // a meal is a meal, not a walk to school
	}
	if v.IsChild {
		if !w.olderChild(i) {
			return false
		}
	} else if !v.wasTeacher {
		return false
	}
	return w.atSchoolNow(i) || v.shift.Goal == "school" || v.Action == "school" || v.Action == "teach"
}

// schoolPresence counts one tick stood at the school's door during the
// morning, for the midnight count of a morning.
func (w *World) schoolPresence(i int) {
	tod := w.tick % DayTicks
	if tod < schoolMorningStart || tod >= schoolMorningEnd {
		return
	}
	if !w.schoolOpen() {
		return
	}
	if w.atSchoolNow(i) {
		w.villagers[i].atSchoolTicks++
	}
}

// schoolMorningTurn is the midnight turn for the morning that just ended:
// every older child and the teacher stood at the door for two hours or
// more counts one morning. Writing first, then a job. It returns the
// children taught at school, who do not also learn at home.
func (w *World) schoolMorningTurn() map[int]bool {
	taught := map[int]bool{}
	if !w.teacherOn() {
		return taught
	}
	teacher := -1
	for i, v := range w.villagers {
		if !v.Dead && !v.IsChild && v.wasTeacher && v.CanWrite && v.atSchoolTicks >= schoolMinTicks {
			teacher = i
			break
		}
	}
	if teacher < 0 {
		return taught
	}
	for j := range w.villagers {
		c := &w.villagers[j]
		if !w.olderChild(j) || c.atSchoolTicks < schoolMinTicks {
			continue
		}
		c.schoolMornings++
		taught[j] = true
		if c.CanWrite {
			w.learnFromSchool(j, teacher)
			continue
		}
		c.writeDays += w.Rule("school_morning_days")
		// Writing at school takes `school_mornings` mornings; the same
		// mornings also count as home days, so a child partly taught at
		// home and partly at school reaches `school_home_days` first
		// when the two rules do not line up.
		if c.writeDays >= w.Rule("school_home_days") || c.schoolMornings >= w.Rule("school_mornings") {
			c.CanWrite = true
			w.say("%s learned to write at school.", c.Name)
		}
	}
	return taught
}

// schoolSubject is the index in ShiftJobs of the job child i learns from
// teacher t, after it can write: the job it likes best that the teacher
// knows well or the archive has a book about, else the teacher's best
// job. It only reads the world.
func (w *World) schoolSubject(i, t int) int {
	tp := &w.villagers[t].person
	_, hasArchive := w.archive()
	book := func(job string) bool {
		if !hasArchive {
			return false
		}
		bi, _ := w.archive()
		for _, bk := range w.buildings[bi].Books {
			if bk.Subject == job {
				return true
			}
		}
		return false
	}
	k := -1
	for _, job := range w.tastes(i) {
		if idx := slices.Index(ShiftJobs, job); idx >= 0 && (w.level(tp.Work[idx]) >= skilled || book(job)) {
			k = idx
			break
		}
	}
	if k < 0 {
		k = slices.Index(tp.Work[:], slices.Max(tp.Work[:]))
	}
	return k
}

// learnFromSchool teaches child i one morning with teacher t, after it
// can write: the job schoolSubject names. Twice what a day beside a
// parent teaches, with no care penalty for an old teacher, never past
// level 2.
func (w *World) learnFromSchool(i, t int) {
	p, tp := &w.villagers[i].person, &w.villagers[t].person
	k := w.schoolSubject(i, t)
	_, hasArchive := w.archive()
	book := func(job string) bool {
		if !hasArchive {
			return false
		}
		bi, _ := w.archive()
		for _, bk := range w.buildings[bi].Books {
			if bk.Subject == job {
				return true
			}
		}
		return false
	}
	eff := w.level(tp.Work[k])
	if eff < skilled && book(ShiftJobs[k]) {
		eff = skilled
	}
	gain := 2 * w.Rule("teach_work") * eff * (5 + p.Stats[Intelligence]) / 10
	most := min(tp.Work[k], w.Rule("level_work")*taught*taught)
	p.Work[k] = max(p.Work[k], min(most, p.Work[k]+gain))
}

// cleverestAdult is who thinks of writing things down: the cleverest grown-up
// alive (peopleOn), else one picked by the seed. -1 when no grown-up lives.
func (w *World) cleverestAdult() int {
	var adults []int
	for j := range w.villagers {
		if !w.villagers[j].Dead && !w.villagers[j].IsChild {
			adults = append(adults, j)
		}
	}
	if len(adults) == 0 {
		return -1
	}
	best := adults[0]
	if w.peopleOn() {
		for _, j := range adults[1:] {
			if w.ideaPoints(j) > w.ideaPoints(best) {
				best = j // ties to the lowest index
			}
		}
	} else {
		best = adults[w.dice(len(adults), "writing idea", w.tick)]
	}
	return best
}

// workshopIdeaDue is the day's turn with the rule on: if the first workshop
// finished `school_idea_days` ago and still nobody living can write, the
// cleverest grown-up thinks of writing anyway — the idea does not wait for
// a craft to be lost for ever. A workshop that already stands when the rule
// first looks (a loaded world) counts from the first turn seen, so a
// prepared world can set `workshopDone` itself.
func (w *World) workshopIdeaDue() {
	if !w.schoolOn() || w.anyCanWrite() {
		return
	}
	if w.workshopDone == 0 {
		if !w.workshopStands() {
			return
		}
		w.workshopDone = w.tick
	}
	if !w.workshopStands() {
		return
	}
	if w.tick < w.workshopDone+w.Rule("school_idea_days")*DayTicks {
		return
	}
	if best := w.cleverestAdult(); best >= 0 {
		w.villagers[best].CanWrite = true
		w.say("%s thought of writing things down, %d days after the first workshop.", w.villagers[best].Name, w.Rule("school_idea_days"))
		w.lifeNote(best, LifeIdea, 0, 0, "", "")
	}
}

// hashSchool adds what the rule knows to the state hash: when the first
// workshop finished, whether the first teacher was announced, and every
// child's days of home learning and mornings at school. It runs only
// with the rule on.
func (w *World) hashSchool(h *quickHash) {
	putInt(h, int64(w.workshopDone))
	putByte(h, b2(w.teacherAnnounced))
	for i := range w.villagers {
		putInt(h, int64(w.villagers[i].writeDays))
		putInt(h, int64(w.villagers[i].schoolMornings))
		putInt(h, int64(w.villagers[i].atSchoolTicks))
		putByte(h, b2(w.villagers[i].wasTeacher))
	}
}
