package sim

import (
	"strings"
	"testing"
)

// TestSchoolLesson — SchoolLesson, the child's panel progress: the
// larger of the mornings counted and the home days converted back
// (writeDays already grows by three a morning, so the two are not
// added), never need-1 or more while it cannot write, the job it
// learns once it can write, and no line at all when the school burns,
// the rule goes off, or the child is small or grown up.
func TestSchoolLesson(t *testing.T) {
	// A mix: 15 days at home and two mornings. The mornings add
	// three home days each, so writeDays is 21 and 21/3 is 7 of 10.
	w := schoolMorningWorld(t, 100)
	w.villagers[0].wasTeacher = true
	w.villagers[1].writeDays = 15
	for range 2 {
		standCounts(w, 0, 12)
		standCounts(w, 1, 12)
		w.schoolMorningTurn()
		w.villagers[0].atSchoolTicks, w.villagers[1].atSchoolTicks = 0, 0
	}
	if got := w.villagers[1].writeDays; got != 21 {
		t.Fatalf("writeDays %d after 15 home days and 2 mornings, want 21", got)
	}
	if days, need, learns, ok := w.SchoolLesson(1); !ok || days != 7 || need != 10 || learns != "" {
		t.Fatalf("SchoolLesson = %d of %d, learns %q, ok %v; want 7 of 10, learns \"\", ok", days, need, learns, ok)
	}

	// At the door today, with no morning counted yet: a lesson, 0 of 10.
	// (schoolMorningWorld leaves both at the door; give the pupil ticks.)
	w = schoolMorningWorld(t, 100)
	w.villagers[1].atSchoolTicks = 5
	if days, need, _, ok := w.SchoolLesson(1); !ok || days != 0 || need != 10 {
		t.Fatalf("SchoolLesson at the door = %d of %d, ok %v; want 0 of 10, ok", days, need, ok)
	}

	// Never need-1 or more while it cannot write, however large
	// writeDays is.
	w = schoolMorningWorld(t, 100)
	w.villagers[1].schoolMornings = 2
	w.villagers[1].writeDays = 99
	if days, _, _, ok := w.SchoolLesson(1); !ok || days != 9 {
		t.Fatalf("SchoolLesson = %d, ok %v; want 9 (need-1), ok", days, ok)
	}

	// A child that can write learns the job schoolSubject names:
	// farming, the job it likes and the teacher knows well.
	w = schoolMorningWorld(t, 250)
	w.villagers[0].wasTeacher = true
	w.villagers[0].person.Work[0] = 600 // farmer, level skilled
	w.villagers[1].CanWrite = true
	w.villagers[1].schoolMornings = 10
	w.villagers[1].person.Likes = "farmer"
	if days, need, learns, ok := w.SchoolLesson(1); !ok || days != 10 || need != 10 || learns != "farmer" {
		t.Fatalf("SchoolLesson = %d of %d, learns %q, ok %v; want 10 of 10, learns farmer, ok", days, need, learns, ok)
	}
	// Reading the lesson changes nothing in the world.
	before := w.StateHash()
	_, _, _, _ = w.SchoolLesson(1)
	if w.StateHash() != before {
		t.Fatal("reading SchoolLesson changed the state hash")
	}

	// Nobody teaching today: the lesson stands, but there is no job.
	w = schoolMorningWorld(t, 100)
	w.villagers[1].CanWrite = true
	w.villagers[1].schoolMornings = 10
	if _, _, learns, ok := w.SchoolLesson(1); !ok || learns != "" {
		t.Fatalf("SchoolLesson with no teacher = learns %q, ok %v; want \"\", ok", learns, ok)
	}

	// The school burns down: the lesson goes, and the home teacher's
	// line comes back (the parent can write).
	w = schoolMorningWorld(t, 100)
	w.villagers[1].schoolMornings = 2
	if _, _, _, ok := w.SchoolLesson(1); !ok {
		t.Fatal("no lesson before the fire")
	}
	w.buildings[len(w.buildings)-1].Task = "ruin"
	w.buildings[len(w.buildings)-1].Burn = 1
	if _, _, _, ok := w.SchoolLesson(1); ok {
		t.Fatal("a lesson after the school burned down")
	}
	if _, _, _, ok := w.HomeTeacher(1); !ok {
		t.Fatal("the home teacher does not come back after the school burned")
	}

	// The rule switched off: no lesson.
	w = schoolMorningWorld(t, 100)
	w.villagers[1].schoolMornings = 2
	if err := w.SetRule("school", 0); err != nil {
		t.Fatal(err)
	}
	if _, _, _, ok := w.SchoolLesson(1); ok {
		t.Fatal("a lesson with the school rule off")
	}

	// A small child and a grown-up: no lesson.
	small := schoolHomeWorld(t, 0, 1, 10) // first half of childhood
	small.buildings = append(small.buildings, Building{Kind: "school", X: 20, Y: 20, Done: true})
	small.villagers[1].schoolMornings = 2
	if _, _, _, ok := small.SchoolLesson(1); ok {
		t.Fatal("a small child has a school lesson")
	}
	w = schoolMorningWorld(t, 100)
	w.villagers[0].schoolMornings = 2
	w.villagers[0].atSchoolTicks = 5
	if _, _, _, ok := w.SchoolLesson(0); ok {
		t.Fatal("a grown-up has a school lesson")
	}

	// A loaded save gives the same numbers.
	w = schoolMorningWorld(t, 100)
	w.villagers[0].wasTeacher = true
	w.villagers[1].schoolMornings = 2
	w.villagers[1].writeDays = 21
	wantDays, wantNeed, wantLearns, wantOK := w.SchoolLesson(1)
	loaded, err := LoadSave(w.Snapshot())
	if err != nil {
		t.Fatalf("LoadSave: %v", err)
	}
	if loaded.StateHash() != w.StateHash() {
		t.Fatal("the loaded world does not carry the hash it was saved with")
	}
	if days, need, learns, ok := loaded.SchoolLesson(1); days != wantDays || need != wantNeed || learns != wantLearns || ok != wantOK {
		t.Fatalf("loaded SchoolLesson = %d of %d, learns %q, ok %v; want %d of %d, learns %q, ok %v", days, need, learns, ok, wantDays, wantNeed, wantLearns, wantOK)
	}
}

// TestSchoolPupilsOfTeacher — SchoolPupils names, in villagers order,
// the children who go to school, and only for today's teacher while a
// school stands: not for anybody else, not after the teacher dies in
// the morning, not after the school burns, not with the rule off, and
// the old teacher loses the line when somebody else teaches the next
// morning. It also pins the afternoon focus line and Gives.
func TestSchoolPupilsOfTeacher(t *testing.T) {
	equalNames := func(got, want []string) bool {
		if len(got) != len(want) {
			return false
		}
		for i := range got {
			if got[i] != want[i] {
				return false
			}
		}
		return true
	}
	// The teacher's pupils, and only the teacher's.
	w := schoolMorningWorld(t, 100)
	w.villagers[0].wasTeacher = true
	w.villagers[1].schoolMornings = 1
	if got := w.SchoolPupils(0); !equalNames(got, []string{w.villagers[1].Name}) {
		t.Fatalf("SchoolPupils(teacher) = %v, want [%s]", got, w.villagers[1].Name)
	}
	if got := w.SchoolPupils(1); got != nil {
		t.Fatalf("SchoolPupils(pupil) = %v, want nil", got)
	}
	if got := w.SchoolPupils(2); got != nil {
		t.Fatalf("SchoolPupils(other) = %v, want nil", got)
	}
	// The teacher dies in the morning: nobody teaches.
	w.villagers[0].Dead = true
	if got := w.SchoolPupils(0); got != nil {
		t.Fatalf("SchoolPupils(dead teacher) = %v, want nil", got)
	}
	// The school burns down.
	w = schoolMorningWorld(t, 100)
	w.villagers[0].wasTeacher = true
	w.villagers[1].schoolMornings = 1
	w.buildings[len(w.buildings)-1].Task = "ruin"
	w.buildings[len(w.buildings)-1].Burn = 1
	if got := w.SchoolPupils(0); got != nil {
		t.Fatalf("SchoolPupils after the school burned = %v, want nil", got)
	}
	// The next morning somebody else is the teacher: the old one
	// loses the line, the new one gets it.
	w = schoolMorningWorld(t, 100)
	w.villagers[0].wasTeacher = true
	w.villagers[1].schoolMornings = 1
	w.villagers[0].wasTeacher = false
	w.villagers[2].wasTeacher = true
	if got := w.SchoolPupils(0); got != nil {
		t.Fatalf("SchoolPupils(old teacher) = %v, want nil", got)
	}
	if got := w.SchoolPupils(2); !equalNames(got, []string{w.villagers[1].Name}) {
		t.Fatalf("SchoolPupils(new teacher) = %v, want [%s]", got, w.villagers[1].Name)
	}
	// The rule off.
	w = schoolMorningWorld(t, 100)
	w.villagers[0].wasTeacher = true
	w.villagers[1].schoolMornings = 1
	if err := w.SetRule("school", 0); err != nil {
		t.Fatal(err)
	}
	if got := w.SchoolPupils(0); got != nil {
		t.Fatalf("SchoolPupils with the school rule off = %v, want nil", got)
	}
	// After noon nobody teaches: the teacher helps with the harvest.
	// Before noon the teaching line stays.
	w = schoolMorningWorld(t, 100)
	tv := &w.villagers[0]
	tv.Hunger, tv.Energy = 0, 100
	tv.wasTeacher = true
	tv.shift.Do = "teacher"
	w.tick = 60
	if f := w.Focus(0); f.Short != "teacher" || !strings.HasPrefix(f.Full, "teacher: teaching at the school, food for ") {
		t.Fatalf("teacher before noon: focus = %+v, want the teaching line", f)
	}
	w.tick = 80 // 13:20, past schoolMorningEnd
	if f := w.Focus(0); f.Short != "teacher" || !strings.HasPrefix(f.Full, "teacher: helping with the harvest, food for ") {
		t.Fatalf("teacher after noon: focus = %+v, want the helping-with-the-harvest line", f)
	}
	// Gives: one pupil, two pupils, none.
	w = schoolMorningWorld(t, 100)
	w.villagers[1].schoolMornings = 1
	if got := w.Gives(len(w.buildings) - 1); got != "1 pupil learns here in the morning." {
		t.Fatalf("Gives with one pupil = %q, want %q", got, "1 pupil learns here in the morning.")
	}
	w.villagers[2].IsChild = true
	w.villagers[2].bornTick = -50 * DayTicks
	w.villagers[2].schoolMornings = 1
	if got := w.Gives(len(w.buildings) - 1); got != "2 pupils learn here in the morning." {
		t.Fatalf("Gives with two pupils = %q, want %q", got, "2 pupils learn here in the morning.")
	}
	w.villagers[1].schoolMornings, w.villagers[1].atSchoolTicks = 0, 0
	w.villagers[2].schoolMornings, w.villagers[2].atSchoolTicks = 0, 0
	if got := w.Gives(len(w.buildings) - 1); got != "No pupils now." {
		t.Fatalf("Gives with no pupils = %q, want %q", got, "No pupils now.")
	}
}
