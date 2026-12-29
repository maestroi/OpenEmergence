package sim

import "testing"

// TestSchoolSavesMidMorning — a save in the middle of a school morning
// carries the door ticks, who taught, and a child's mixed home and school
// progress; a loaded world goes on from them, and tampering with any of
// them changes the hash with the rule on and not with it off.
func TestSchoolSavesMidMorning(t *testing.T) {
	w := schoolMorningWorld(t, 100)
	// Three days at home, then one morning, then five ticks of the next.
	for range 3 {
		w.homeWriting(nil)
	}
	w.villagers[0].wasTeacher = true
	standCounts(w, 0, 12)
	standCounts(w, 1, 12)
	w.schoolMorningTurn()
	w.villagers[0].atSchoolTicks, w.villagers[1].atSchoolTicks = 0, 0 // midnight resets, as childWriting does
	w.villagers[0].wasTeacher = true
	standCounts(w, 0, 5)
	standCounts(w, 1, 5)

	doc := w.Snapshot()
	if got := doc.Villagers[1].WriteDays; got != 6 {
		t.Fatalf("saved writeDays %d, want 6 (3 home days + one morning)", got)
	}
	if got := doc.Villagers[1].SchoolMornings; got != 1 {
		t.Fatalf("saved schoolMornings %d, want 1", got)
	}
	if got := doc.Villagers[1].AtSchoolTicks; got != 5 {
		t.Fatalf("saved atSchoolTicks %d, want 5", got)
	}
	if !doc.Villagers[0].WasTeacher {
		t.Fatal("the save does not carry who taught this morning")
	}
	loaded, err := LoadSave(doc)
	if err != nil {
		t.Fatalf("LoadSave: %v", err)
	}
	if loaded.villagers[1].writeDays != 6 || loaded.villagers[1].schoolMornings != 1 ||
		loaded.villagers[1].atSchoolTicks != 5 || !loaded.villagers[0].wasTeacher {
		t.Fatal("the loaded world lost the morning in progress")
	}
	if loaded.StateHash() != w.StateHash() {
		t.Fatal("the loaded world does not carry the hash it was saved with")
	}
	// The morning goes on where it left off.
	for range 7 {
		loaded.schoolPresence(0)
		loaded.schoolPresence(1)
	}
	if taught := loaded.schoolMorningTurn(); !taught[1] {
		t.Fatal("the loaded morning does not count")
	}
	if loaded.villagers[1].schoolMornings != 2 || loaded.villagers[1].writeDays != 9 {
		t.Fatalf("after the loaded morning: schoolMornings %d, writeDays %d; want 2, 9",
			loaded.villagers[1].schoolMornings, loaded.villagers[1].writeDays)
	}
	// Tampering with any of the new counts changes the hash.
	for _, tamper := range []func(*World){
		func(w *World) { w.villagers[1].schoolMornings++ },
		func(w *World) { w.villagers[1].atSchoolTicks++ },
		func(w *World) { w.villagers[0].wasTeacher = !w.villagers[0].wasTeacher },
		func(w *World) { w.teacherAnnounced = !w.teacherAnnounced },
	} {
		loaded2, err := LoadSave(doc)
		if err != nil {
			t.Fatalf("LoadSave: %v", err)
		}
		tamper(loaded2)
		if loaded2.StateHash() == w.StateHash() {
			t.Fatal("a tampered morning count does not change the hash with school on")
		}
	}

	off := schoolMorningWorld(t, 100)
	off.SetRule("school", 0)
	before := off.StateHash()
	off.villagers[1].schoolMornings = 9
	off.villagers[1].atSchoolTicks = 9
	off.villagers[0].wasTeacher = true
	off.teacherAnnounced = true
	if off.StateHash() != before {
		t.Fatal("morning counts change the hash with school off")
	}
}
