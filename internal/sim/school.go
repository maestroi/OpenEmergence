package sim

// The rule `school`: children learn to write slowly at home instead of
// knowing it for free from a parent. It counts only while `writing` and
// `care` do; with `school` 0 the old free inheritance (childWriting) is back
// and nothing here runs, so the state hash keeps its old value.
//
// Part 1 of the goal is only the home half: an older child (the second half
// of childhood) with a parent or an old grandparent who can write gains one
// home-equivalent day at each midnight turn, and can write after
// `school_home_days` of them. The count is kept in `writeDays`, in days at
// home, so a school morning can later add three of them. The idea of writing
// also stops waiting for ever: `school_idea_days` after the first workshop
// was finished, the cleverest grown-up thinks of it anyway.

func (w *World) schoolOn() bool { return w.Rule("school") > 0 && w.writingOn() && w.careOn() }

// olderChild reports whether villager j is a child in the second half of its
// childhood — the age home learning starts at.
func (w *World) olderChild(j int) bool {
	v := &w.villagers[j]
	return !v.Dead && v.IsChild && !w.Small(j)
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
// `school_home_days` it can write, and the feed says so.
func (w *World) homeWriting() {
	if !w.schoolOn() {
		return
	}
	for j := range w.villagers {
		c := &w.villagers[j]
		if c.Dead || !c.IsChild || c.CanWrite || !w.olderChild(j) {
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
		w.lifeNote(best, LifeIdea, 0, "", "")
	}
}

// hashSchool adds what the rule knows to the state hash: when the first
// workshop finished and every child's days of home learning. It runs only
// with the rule on.
func (w *World) hashSchool(h *quickHash) {
	putInt(h, int64(w.workshopDone))
	for i := range w.villagers {
		putInt(h, int64(w.villagers[i].writeDays))
	}
}
