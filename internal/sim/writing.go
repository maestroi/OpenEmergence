package sim

import "slices"

// Writing: the village learns to keep what it knows. The idea comes with the
// first loss after the workshop stands, to the cleverest adult alive; the
// village builds an archive and fills it with books, one per subject — the
// eight jobs and how to build a well. A subject nobody living knows well can
// be read back from its book, up to the level at which somebody counts as
// skilled, never more. Everything here asks writingOn() first; with the rule
// off nothing changes and the state hash keeps its old value.

func (w *World) writingOn() bool { return w.ruleAt(ruleWriting) > 0 }

// Book is one book kept in an archive: one per subject at a time.
type Book struct {
	Subject string `json:"subject"` // a ShiftJobs job, or "well"
	Author  string `json:"author"`
	Day     int    `json:"day"` // the day it was written, counted from day 1
}

// bookSubjects is every subject a book can be about, in writing order.
var bookSubjects = func() []string {
	out := slices.Clone(ShiftJobs)
	return append(out, "well")
}()

// subjectLabel is how a subject reads in a sentence about a book: fishing,
// not fisher; building a well, not well. Every job reads as the work
// itself, so no subject is left as a job title.
func subjectLabel(subject string) string {
	switch subject {
	case "farmer":
		return "farming"
	case "forager":
		return "foraging"
	case "fisher":
		return "fishing"
	case "woodcutter":
		return "woodcutting"
	case "quarrier":
		return "quarrying"
	case "builder":
		return "building"
	case "hauler":
		return "hauling"
	case "toolmaker":
		return "toolmaking"
	case "well":
		return "building a well"
	}
	return subject
}

// knowsSubjectWell reports whether living villager i knows the subject well:
// a job at the level from which the feed calls somebody skilled, or the well.
func (w *World) knowsSubjectWell(i int, subject string) bool {
	v := &w.villagers[i]
	if v.Dead {
		return false
	}
	if subject == "well" {
		return slices.Contains(v.Knows, "well")
	}
	k := slices.Index(ShiftJobs, subject)
	return k >= 0 && w.level(v.person.Work[k]) >= skilled
}

// subjectKnown reports whether somebody living knows the subject well.
func (w *World) subjectKnown(subject string) bool {
	for i := range w.villagers {
		if w.knowsSubjectWell(i, subject) {
			return true
		}
	}
	return false
}

// SubjectKnown is subjectKnown for whoever watches.
func (w *World) SubjectKnown(subject string) bool { return w.subjectKnown(subject) }

// anyCanWrite reports whether somebody living can write.
func (w *World) anyCanWrite() bool {
	for i := range w.villagers {
		if !w.villagers[i].Dead && w.villagers[i].CanWrite {
			return true
		}
	}
	return false
}

// workshopStands reports whether a finished workshop stands.
func (w *World) workshopStands() bool {
	for _, b := range w.buildings {
		if b.Kind == "workshop" && b.Done {
			return true
		}
	}
	return false
}

// wantsArchive reports whether the village wants an archive now: the rule on,
// a town, somebody living who can write, and none standing or begun.
func (w *World) wantsArchive() bool {
	if !w.writingOn() || w.stage < 2 || !w.anyCanWrite() {
		return false
	}
	for _, b := range w.buildings {
		if b.Kind == "archive" && b.Task != "ruin" {
			return false
		}
	}
	return true
}

// archive is the index of the finished, usable archive, ok false when there
// is none.
func (w *World) archive() (bi int, ok bool) {
	for i, b := range w.buildings {
		if b.Kind == "archive" && usable(b) {
			return i, true
		}
	}
	return -1, false
}

// writingIdea is called beside w.lost(i) and w.lastWellKnower(i) in the death
// block, whatever the cause: when the dead one was the last who knew a job
// well or the last who knew how to build a well, and the workshop stands and
// nobody living can write yet, the cleverest adult alive thinks of writing
// things down for certain. With `people` 0 any adult may be chosen, by the
// seed.
func (w *World) writingIdea(i int) {
	if !w.writingOn() || !w.workshopStands() || w.anyCanWrite() {
		return
	}
	dead := &w.villagers[i]
	loss := slices.Contains(dead.Knows, "well") && !w.anyKnowsWell()
	if !loss && w.peopleOn() {
		for k, work := range dead.person.Work {
			if w.level(work) >= skilled && !slices.ContainsFunc(w.villagers, func(o Villager) bool {
				return !o.Dead && w.level(o.person.Work[k]) >= skilled
			}) {
				loss = true
				break
			}
		}
	}
	if !loss {
		return
	}
	best := w.cleverestAdult() // school.go
	if best < 0 {
		return
	}
	w.villagers[best].CanWrite = true
	w.say("%s thought of writing things down.", w.villagers[best].Name)
	w.lifeNote(best, LifeIdea, 0, 0, "", "")
}

// lifeNote writes one line of villager i's life story, for the book in
// lives.go. The book only looks, so this never touches the state hash.
// who is a life-book ID (not a villager index); by names the book's
// author for LifeLearned, so the story still says who wrote it when
// the author is no longer in the villagers list.
func (w *World) lifeNote(i int, kind string, who, n int, what, by string) {
	if i < 0 || i >= len(w.lives.Places) {
		return
	}
	id := w.lives.Places[i]
	if p := w.lives.Find(id); p != nil {
		p.Events = append(p.Events, LifeEvent{Tick: w.tick, Kind: kind, Who: who, N: n, What: what, By: by})
	}
}

// childWriting is the midnight turn beside childKnowledge. With the rule
// `school` on, an older child learns slowly at home instead (school.go);
// with it off, a child with a living parent who can write can write, without
// a line — the old game, unchanged.
func (w *World) childWriting() {
	if !w.writingOn() {
		return
	}
	if w.schoolOn() {
		taught := w.schoolMorningTurn() // school.go: this morning's mornings count first
		w.homeWriting(taught)
		for i := range w.villagers { // the morning is over: the day's door ticks start again
			w.villagers[i].atSchoolTicks = 0
		}
		return
	}
	for j := range w.villagers {
		c := &w.villagers[j]
		if c.Dead || !c.IsChild || c.CanWrite {
			continue
		}
		for _, p := range c.shift.Parents {
			if p > 0 && !w.villagers[p-1].Dead && w.villagers[p-1].CanWrite {
				c.CanWrite = true
				break
			}
		}
	}
}

// archiveBuildTick is called from the build case of execute on every tick of
// work on an archive site, before the archive can be finished: the builder's
// last build tick is kept, a writer who builds marks the site, and a builder
// who cannot write yet learns it when a writer has worked on the same site.
// The site carries the mark, not a six-tick window beside the writer: a
// writer who builds once and walks away still teaches the builders who
// work on it afterwards.
func (w *World) archiveBuildTick(i, si int) {
	if !w.writingOn() {
		return
	}
	v := &w.villagers[i]
	v.ArchiveBuilt = w.tick
	b := &w.buildings[si]
	if v.CanWrite {
		b.WriterBuilt = true
		return
	}
	if b.WriterBuilt && !v.IsChild { // children learn at home or school, not on a site
		v.CanWrite = true
	}
}

// openArchiveSite is the index of an unfinished archive site that is a new
// building (not an upgrade or a ruin), -1 when there is none.
func (w *World) openArchiveSite() int {
	for i, b := range w.buildings {
		if b.Kind == "archive" && !b.Done && b.Task == "" {
			return i
		}
	}
	return -1
}

// archiveBuildWork is one tick of building the archive for a villager who
// can write, while its site is open: the idea holder and the other writers
// build it beside the builders, so CanWrite spreads to them through
// archiveBuildTick. Without this the archive is raised by builders alone
// in a few ticks, the writer never stands beside them, and nobody else
// ever learns to write. It reports "" with a path when a walk has begun,
// like archiveWork; when there is no open archive site or the villager
// cannot write it reports nothing and the day's job carries on.
func (w *World) archiveBuildWork(i int) (act, note string) {
	if !w.writingOn() || !w.villagers[i].CanWrite {
		return "", ""
	}
	si := w.openArchiveSite()
	if si < 0 {
		return "", ""
	}
	v, b := &w.villagers[i], &w.buildings[si]
	ready := b.WoodNeed+b.StoneNeed == 0
	beside := func(t int) bool { return w.siteAdjacentTo(t) == si }
	if ready || b.WoodNeed > 0 && v.CarryWood > 0 || b.StoneNeed > 0 && v.CarryStone > 0 {
		if beside(v.Y*w.size + v.X) {
			if !ready && w.do(i, "deliver", "") {
				return "deliver", ""
			}
			if ready {
				if w.finishKind = ""; w.do(i, "build", "") {
					if w.finishKind != "" {
						note = w.finishKind + " finished"
					}
					return "build", note
				}
			}
		}
		if x, y, ok := w.find(i, beside); ok {
			w.walkTo(i, x, y, "")
		}
		return "", ""
	}
	if b.WoodNeed > 0 && w.village.Wood > 0 || b.StoneNeed > 0 && w.village.Stone > 0 {
		if !w.nextToStorehouse(v.Y*w.size + v.X) {
			if x, y, ok := w.find(i, w.nextToStorehouse); ok {
				w.walkTo(i, x, y, "")
			}
			return "", ""
		}
		room := w.Rule("carry_cap") - v.carryTotal()
		wood := min(room, b.WoodNeed, w.village.Wood)
		stone := min(room-wood, b.StoneNeed, w.village.Stone)
		w.village.Wood, v.CarryWood = w.village.Wood-wood, v.CarryWood+wood
		w.village.Stone, v.CarryStone = w.village.Stone-stone, v.CarryStone+stone
		v.Action = "take"
		return "take", ""
	}
	return w.cut(i, b.WoodNeed > 0, 6), ""
}

// atArchiveDoor reports whether villager i stands at the archive's door.
func (b *Building) atArchiveDoor(x, y int) bool {
	_, fh := b.Span()
	return y == b.Y+fh && x >= b.X && x < b.X+2
}

// goArchiveDoor walks villager i to the archive's door when it is not there
// already; it reports whether it stands at the door now. Starting a walk is
// not standing there: it returns false and leaves the path for shiftStep to
// walk, because trying the work in the same tick would clear the walk
// (execute drops the path for any action but move_to) and the villager
// would never arrive.
func (w *World) goArchiveDoor(i int, b Building) bool {
	v := &w.villagers[i]
	if b.atArchiveDoor(v.X, v.Y) {
		return true
	}
	_, fh := b.Span()
	// Goal "archive": the hunger branch of shiftStep leaves this walk alone
	// while a store walk from here would still land at or below the health
	// line — the archive can stand far from the store, and a hungry walker
	// would otherwise turn back every time. Once the projection passes,
	// the meal comes first.
	w.walkTo(i, b.X, b.Y+fh, "archive")
	return false
}

// atArchiveNow reports whether villager i stands at a finished, usable
// archive's door. The hunger branch of shiftStep leaves such a villager
// alone while a store walk from here would still land at or below the
// health line: it has come to write or read, and archiveWork runs next.
func (w *World) atArchiveNow(i int) bool {
	bi, ok := w.archive()
	return ok && w.buildings[bi].atArchiveDoor(w.villagers[i].X, w.villagers[i].Y)
}

// busyWith reports the subject villager j is mid-work on in the archive,
// "" when it is not working on a book.
func (w *World) busyWith(j int, bi int) string {
	v := &w.villagers[j]
	if (v.workKind == "write" || v.workKind == "read") && v.workTile == bi && v.bookWork > 0 {
		return v.bookSubject
	}
	return ""
}

// archiveWork is one tick of book work for villager i, called from shiftStep
// before the job: a book in the making goes on, else a subject nobody living
// knows well that has a book is read, else a subject i knows well that has
// no book is written. Never while the village is short of food or fighting
// a fire, and one person at a time on a subject.
func (w *World) archiveWork(i int) (act, note string) {
	if !w.writingOn() || w.short() || w.fire != nil {
		return "", ""
	}
	bi, ok := w.archive()
	if !ok {
		return "", ""
	}
	b := w.buildings[bi]
	if s := w.busyWith(i, bi); s != "" {
		if w.goArchiveDoor(i, b) && w.do(i, w.villagers[i].workKind, s) {
			return w.villagers[i].workKind, ""
		}
		return "", ""
	}
	for _, bk := range b.Books {
		if w.subjectKnown(bk.Subject) {
			continue
		}
		taken := false
		for j := range w.villagers {
			if j != i && w.busyWith(j, bi) == bk.Subject {
				taken = true
				break
			}
		}
		if taken {
			continue
		}
		if w.goArchiveDoor(i, b) && w.do(i, "read", bk.Subject) {
			return "read", ""
		}
		return "", ""
	}
	if !w.villagers[i].CanWrite || w.village.Wood < w.Rule("writing_wood") {
		return "", ""
	}
	for _, subject := range bookSubjects {
		if !w.knowsSubjectWell(i, subject) {
			continue
		}
		if slices.ContainsFunc(b.Books, func(bk Book) bool { return bk.Subject == subject }) {
			continue
		}
		taken := false
		for j := range w.villagers {
			if j != i && w.busyWith(j, bi) == subject {
				taken = true
				break
			}
		}
		if taken {
			continue
		}
		if w.goArchiveDoor(i, b) && w.do(i, "write", subject) {
			return "write", ""
		}
		return "", ""
	}
	return "", ""
}

// hashWriting adds what the rule knows to the state hash: the books kept in
// the archives and every villager's can-write, work in flight and last
// archive build tick. It runs only with the rule on.
func (w *World) hashWriting(h *quickHash) {
	for _, b := range w.buildings {
		if b.Kind != "archive" {
			continue
		}
		putByte(h, b2(b.WriterBuilt))
		putInt(h, int64(len(b.Books)))
		for _, bk := range b.Books {
			putStr(h, bk.Subject)
			putStr(h, bk.Author)
			putInt(h, int64(bk.Day))
		}
	}
	for i := range w.villagers {
		v := &w.villagers[i]
		putByte(h, b2(v.CanWrite))
		putInt(h, int64(v.bookWork))
		putStr(h, v.bookSubject)
		putInt(h, int64(v.ArchiveBuilt))
	}
}
