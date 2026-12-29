package sim

import (
	"slices"
	"testing"
)

// schoolHomeWorld is a quiet NewWorld(1) with the school rules on: child is
// an older child of parent, and parent can write. w.tick is 0, the calendar
// ages, and nobody is hungry or tired, so the midnight turns are the only
// thing that matters.
func schoolHomeWorld(t *testing.T, parent, child int, childAgeDays int) *World {
	t.Helper()
	w := NewWorld(1)
	w.SetBrain(always("none"))
	w.calendar = calendar{Year: 1, Ages: true}
	w.village = Village{Food: 500, Wood: 500, Stone: 500}
	w.Rules().Set("hunger_per_tick", 0)
	for i := range w.villagers {
		v := &w.villagers[i]
		v.Hunger, v.Energy, v.Health = 0, 100, 100
		v.person.Stats = [4]int{5, 5, 5, 5}
	}
	p, c := &w.villagers[parent], &w.villagers[child]
	p.CanWrite = true
	p.bornTick = -100 * DayTicks
	c.IsChild = true
	c.bornTick = -childAgeDays * DayTicks
	c.shift.Parents = [2]int{parent + 1, 0}
	return w
}

// TestSchoolHomeLearningThirtyDays — an older child learns to write at home
// in school_home_days days, one a day, and not a day early; a small child
// does not learn at all, and nobody is born knowing it.
func TestSchoolHomeLearningThirtyDays(t *testing.T) {
	w := schoolHomeWorld(t, 0, 1, 50) // 50 of 80 days: older half
	if w.villagers[1].CanWrite {
		t.Fatal("the child knows how to write before it has learned it")
	}
	for day := 1; day <= 29; day++ {
		w.childWriting()
		if w.villagers[1].CanWrite {
			t.Fatalf("the child can write after %d days at home, want 30", day)
		}
		if got := w.villagers[1].writeDays; got != day {
			t.Fatalf("writeDays %d after %d days, want %d", got, day, day)
		}
	}
	w.childWriting()
	if !w.villagers[1].CanWrite {
		t.Fatal("the child cannot write after 30 days at home")
	}
	if !said(w, "learned to write from Mira.") {
		t.Fatal("the feed does not say the child learned to write from its parent")
	}
	if _, _, _, ok := w.HomeTeacher(1); ok {
		t.Fatal("a child who can write still shows as learning at home")
	}

	small := schoolHomeWorld(t, 0, 1, 10) // first half of childhood
	for range 40 {
		small.childWriting()
	}
	if small.villagers[1].CanWrite || small.villagers[1].writeDays != 0 {
		t.Fatal("a small child learned to write at home")
	}
	if _, _, _, ok := small.HomeTeacher(1); ok {
		t.Fatal("a small child shows a home teacher")
	}
}

// TestSchoolHomeTeacherIsParentOrOldGrandparent — the teacher is an old
// grandparent who can write before a parent who can, and a parent counts
// when no old grandparent can write.
func TestSchoolHomeTeacherIsParentOrOldGrandparent(t *testing.T) {
	w := schoolHomeWorld(t, 1, 2, 50) // child 2, parent 1
	// Grandparent 0 is the parent of parent 1, old, and can write.
	w.villagers[0].CanWrite = true
	w.villagers[0].bornTick = -250 * DayTicks // old: past two thirds of a 320-day life
	w.villagers[1].shift.Parents = [2]int{1, 0}
	if name, days, need, ok := w.HomeTeacher(2); !ok || name != w.villagers[0].Name || days != 0 || need != 30 {
		t.Fatalf("HomeTeacher = %q, %d of %d, ok %v; want the old grandparent, 0 of 30", name, days, need, ok)
	}
	w.childWriting()
	if name, days, _, ok := w.HomeTeacher(2); !ok || name != w.villagers[0].Name || days != 1 {
		t.Fatalf("after a day HomeTeacher = %q, %d, ok %v; want the grandparent, 1", name, days, ok)
	}

	// The grandparent cannot write: the parent teaches.
	w.villagers[0].CanWrite = false
	if name, _, _, ok := w.HomeTeacher(2); !ok || name != w.villagers[1].Name {
		t.Fatalf("HomeTeacher = %q, ok %v; want the parent", name, ok)
	}
	// Nobody close can write: no learning.
	w.villagers[1].CanWrite = false
	if _, _, _, ok := w.HomeTeacher(2); ok {
		t.Fatal("a child with nobody close who can write shows a teacher")
	}
	w.childWriting()
	if w.villagers[2].writeDays != 1 { // the one day above still stands; no new day
		t.Fatalf("writeDays %d, want the day it learned, 1", w.villagers[2].writeDays)
	}
}

// TestSchoolOffChildStillLearnsForFree — with school 0 the old game stands:
// a child of a parent who can write knows it at the first midnight turn.
func TestSchoolOffChildStillLearnsForFree(t *testing.T) {
	w := schoolHomeWorld(t, 0, 1, 10) // even a small child, as before
	if err := w.SetRule("school", 0); err != nil {
		t.Fatal(err)
	}
	w.childWriting()
	if !w.villagers[1].CanWrite {
		t.Fatal("with school off, a child of a parent who can write does not know it for free")
	}
}

// TestSchoolMidnightTurnLearns — the home turn really runs at midnight: a
// world standing at 23:xx learns one day when the day turns.
func TestSchoolMidnightTurnLearns(t *testing.T) {
	w := schoolHomeWorld(t, 0, 1, 50)
	w.tick = DayTicks - 1
	w.Tick()
	if got := w.villagers[1].writeDays; got != 1 {
		t.Fatalf("writeDays %d after the midnight turn, want 1", got)
	}
}

// TestSchoolIdeaDeadline — forty days after the first workshop was finished
// and nobody can write, the cleverest grown-up thinks of it anyway, with a
// feed line; a day before, nothing happens; with school off, nothing
// happens at all.
func TestSchoolIdeaDeadline(t *testing.T) {
	w := NewWorld(1)
	w.SetBrain(always("none"))
	w.buildings = append(w.buildings, Building{Kind: "workshop", X: 20, Y: 20, Done: true, Work: 30})
	w.workshopDone = DayTicks // finished on day 1
	w.tick = 40 * DayTicks
	w.workshopIdeaDue()
	if w.anyCanWrite() {
		t.Fatal("somebody thought of writing before forty days after the workshop")
	}
	w.tick = 41 * DayTicks
	w.workshopIdeaDue()
	if !w.anyCanWrite() {
		t.Fatal("nobody thought of writing forty days after the first workshop")
	}
	if !said(w, "40 days after the first workshop.") {
		t.Fatal("the feed does not say the idea came forty days after the first workshop")
	}

	off := NewWorld(1)
	off.SetBrain(always("none"))
	off.buildings = append(off.buildings, Building{Kind: "workshop", X: 20, Y: 20, Done: true, Work: 30})
	off.workshopDone = 10 * DayTicks
	off.tick = 100 * DayTicks
	if err := off.SetRule("school", 0); err != nil {
		t.Fatal(err)
	}
	off.workshopIdeaDue()
	if off.anyCanWrite() {
		t.Fatal("with school off, the deadline idea still fired")
	}

	// A writer already living: no second idea.
	w2 := NewWorld(1)
	w2.SetBrain(always("none"))
	w2.buildings = append(w2.buildings, Building{Kind: "workshop", X: 20, Y: 20, Done: true, Work: 30})
	w2.workshopDone = DayTicks
	w2.tick = 100 * DayTicks
	w2.villagers[0].CanWrite = true
	w2.workshopIdeaDue()
	if said(w2, "thought of writing things down") {
		t.Fatal("the deadline idea fired with a writer alive")
	}
}

// TestSchoolSavesHomeProgress — a child's days at home and the first
// workshop's finish ride the save, and a tampered count changes the hash
// with the rule on and not with it off.
func TestSchoolSavesHomeProgress(t *testing.T) {
	w := schoolHomeWorld(t, 0, 1, 50)
	for range 7 {
		w.childWriting()
	}
	w.workshopDone = 123
	doc := w.Snapshot()
	if got := doc.Villagers[1].WriteDays; got != 7 {
		t.Fatalf("saved writeDays %d, want 7", got)
	}
	if doc.WorkshopDone != 123 {
		t.Fatalf("saved workshopDone %d, want 123", doc.WorkshopDone)
	}
	loaded, err := LoadSave(doc)
	if err != nil {
		t.Fatalf("LoadSave: %v", err)
	}
	if loaded.villagers[1].writeDays != 7 || loaded.workshopDone != 123 {
		t.Fatalf("loaded writeDays %d, workshopDone %d; want 7, 123", loaded.villagers[1].writeDays, loaded.workshopDone)
	}
	if loaded.StateHash() != w.StateHash() {
		t.Fatal("the loaded world does not carry the hash it was saved with")
	}
	loaded.childWriting()
	if loaded.villagers[1].writeDays != 8 {
		t.Fatalf("loaded world learned from %d, want 8", loaded.villagers[1].writeDays)
	}
	loaded.villagers[1].writeDays++
	if loaded.StateHash() == w.StateHash() {
		t.Fatal("a tampered writeDays does not change the hash with school on")
	}

	off := schoolHomeWorld(t, 0, 1, 50)
	off.SetRule("school", 0)
	before := off.StateHash()
	off.villagers[1].writeDays = 9
	off.workshopDone = 999
	if off.StateHash() != before {
		t.Fatal("writeDays or workshopDone change the hash with school off")
	}
}

// TestSchoolOldSaveLoadsOff — a new world runs with school 1; a save from
// before the rule carries no entry for it, loads with 0 and keeps its hash.
func TestSchoolOldSaveLoadsOff(t *testing.T) {
	w := NewWorld(1)
	if got := w.Rule("school"); got != 1 {
		t.Fatalf("a new world runs with school %d, want 1", got)
	}
	if got := w.Rule("school_home_days"); got != 30 {
		t.Fatalf("school_home_days %d, want 30", got)
	}
	if got := w.Rule("school_idea_days"); got != 40 {
		t.Fatalf("school_idea_days %d, want 40", got)
	}
	w.SetRule("school", 0) // the old world the save comes from
	w.SetBrain(always("none"))
	for range 3 * DayTicks {
		w.Tick()
	}
	doc := w.Snapshot()
	doc.Rules = slices.DeleteFunc(doc.Rules, func(r SaveRule) bool { return r.Name == "school" })
	loaded, err := LoadSave(doc)
	if err != nil {
		t.Fatalf("LoadSave: %v", err)
	}
	if got := loaded.Rule("school"); got != 0 {
		t.Fatalf("an old save loaded with school %d, want 0", got)
	}
	if loaded.StateHash() != w.StateHash() {
		t.Fatal("the loaded world does not carry the hash it was saved with")
	}

	// A pre-change document (no RulesFormat) gets school 0 too.
	pre := w.Snapshot()
	pre.RulesFormat, pre.Rules = 0, nil
	loaded2, err := LoadSave(pre)
	if err != nil {
		t.Fatalf("LoadSave pre-change: %v", err)
	}
	if got := loaded2.Rule("school"); got != 0 {
		t.Fatalf("a pre-change save loaded with school %d, want 0", got)
	}
}
