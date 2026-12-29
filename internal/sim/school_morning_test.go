package sim

import (
	"testing"
)

// schoolMorningWorld is schoolHomeWorld with a school standing at (20,20):
// its door is the row y=23, x 20..23. Teacher 0 can write, pupil 1 is an
// older child, and both stand at the door.
func schoolMorningWorld(t *testing.T, teacherBornDays int) *World {
	t.Helper()
	w := schoolHomeWorld(t, 0, 1, 50)
	w.buildings = append(w.buildings, Building{Kind: "school", X: 20, Y: 20, Done: true})
	w.villagers[0].X, w.villagers[0].Y = 20, 23
	w.villagers[0].bornTick = -teacherBornDays * DayTicks
	w.villagers[1].X, w.villagers[1].Y = 21, 23
	w.tick = schoolMorningStart
	return w
}

// standCounts sets i's door ticks by calling schoolPresence that many times
// at 8:00, when school is open.
func standCounts(w *World, i, n int) {
	for range n {
		w.schoolPresence(i)
	}
}

func TestSchoolMorningCountsTwoHours(t *testing.T) {
	w := schoolMorningWorld(t, 100)
	if !w.teacherOn() || !w.schoolOpen() {
		t.Fatal("the school does not stand open in the morning world")
	}
	w.villagers[0].wasTeacher = true
	standCounts(w, 0, 12)
	standCounts(w, 1, 12)
	if w.villagers[0].atSchoolTicks != 12 || w.villagers[1].atSchoolTicks != 12 {
		t.Fatalf("door ticks %d/%d, want 12/12", w.villagers[0].atSchoolTicks, w.villagers[1].atSchoolTicks)
	}
	taught := w.schoolMorningTurn()
	if !taught[1] {
		t.Fatal("a pupil with two hours at the door was not taught")
	}
	if got := w.villagers[1].schoolMornings; got != 1 {
		t.Fatalf("schoolMornings %d, want 1", got)
	}
	if got := w.villagers[1].writeDays; got != 3 {
		t.Fatalf("writeDays %d after one morning, want 3 (a morning is three days at home)", got)
	}
	// Before 8:00 and from noon, standing at the door counts for nothing.
	w.tick = schoolMorningStart - 1
	w.schoolPresence(1)
	w.tick = schoolMorningEnd
	w.schoolPresence(1)
	if w.villagers[1].atSchoolTicks != 12 {
		t.Fatalf("door ticks %d after out-of-window presence, want 12", w.villagers[1].atSchoolTicks)
	}
}

func TestSchoolMorningNeedsBoth(t *testing.T) {
	// Teacher short by one tick: no morning for anybody.
	w := schoolMorningWorld(t, 100)
	w.villagers[0].wasTeacher = true
	standCounts(w, 0, 11)
	standCounts(w, 1, 12)
	if taught := w.schoolMorningTurn(); len(taught) != 0 {
		t.Fatalf("a morning counted with the teacher one tick short: %v", taught)
	}
	if w.villagers[1].schoolMornings != 0 || w.villagers[1].writeDays != 0 {
		t.Fatal("the pupil learned from a morning the teacher missed")
	}

	// Pupil short by one tick: no morning for the pupil.
	w = schoolMorningWorld(t, 100)
	w.villagers[0].wasTeacher = true
	standCounts(w, 0, 12)
	standCounts(w, 1, 11)
	if taught := w.schoolMorningTurn(); len(taught) != 0 {
		t.Fatalf("a morning counted with the pupil one tick short: %v", taught)
	}

	// A teacher who cannot write teaches nobody.
	w = schoolMorningWorld(t, 100)
	w.villagers[0].CanWrite = false
	w.villagers[0].wasTeacher = true
	standCounts(w, 0, 12)
	standCounts(w, 1, 12)
	if taught := w.schoolMorningTurn(); len(taught) != 0 {
		t.Fatal("a morning counted with a teacher who cannot write")
	}
}

func TestSchoolTenMorningsTeachWriting(t *testing.T) {
	w := schoolMorningWorld(t, 100)
	for morning := 1; morning <= 10; morning++ {
		w.villagers[0].wasTeacher = true
		standCounts(w, 0, 12)
		standCounts(w, 1, 12)
		w.schoolMorningTurn()
		w.villagers[0].atSchoolTicks, w.villagers[1].atSchoolTicks = 0, 0
		if morning < 10 && w.villagers[1].CanWrite {
			t.Fatalf("the pupil can write after %d mornings, want 10", morning)
		}
		if got := w.villagers[1].schoolMornings; got != morning {
			t.Fatalf("schoolMornings %d after %d mornings", got, morning)
		}
	}
	if !w.villagers[1].CanWrite {
		t.Fatal("the pupil cannot write after ten mornings")
	}
	if !said(w, "learned to write at school.") {
		t.Fatal("the feed does not say the pupil learned to write at school")
	}
}

func TestSchoolMorningsRuleTeachesWriting(t *testing.T) {
	// A morning counts one home day here, so ten mornings are ten home
	// days — well under `school_home_days` (30). The `school_mornings`
	// rule alone must still make the pupil able to write at ten.
	w := schoolMorningWorld(t, 100)
	if err := w.SetRule("school_morning_days", 1); err != nil {
		t.Fatal(err)
	}
	for morning := 1; morning <= 10; morning++ {
		w.villagers[0].wasTeacher = true
		standCounts(w, 0, 12)
		standCounts(w, 1, 12)
		w.schoolMorningTurn()
		w.villagers[0].atSchoolTicks, w.villagers[1].atSchoolTicks = 0, 0
		if morning < 10 && w.villagers[1].CanWrite {
			t.Fatalf("the pupil can write after %d mornings, want %d", morning, w.Rule("school_mornings"))
		}
	}
	if !w.villagers[1].CanWrite {
		t.Fatal("the pupil cannot write after school_mornings mornings")
	}
	if got := w.villagers[1].writeDays; got != 10 {
		t.Fatalf("writeDays %d, want 10 (one home day a morning)", got)
	}
}

func TestSchoolMorningAndHomeAddUp(t *testing.T) {
	w := schoolMorningWorld(t, 100)
	// Two mornings (6 home days) and twenty-four days at home: writing.
	for range 2 {
		w.villagers[0].wasTeacher = true
		standCounts(w, 0, 12)
		standCounts(w, 1, 12)
		taught := w.schoolMorningTurn()
		if !taught[1] {
			t.Fatal("a school morning was not counted")
		}
		w.homeWriting(taught) // the taught pupil gains no home day
		w.villagers[0].atSchoolTicks, w.villagers[1].atSchoolTicks = 0, 0
	}
	if got := w.villagers[1].writeDays; got != 6 {
		t.Fatalf("writeDays %d after two mornings, want 6", got)
	}
	for range 24 {
		w.homeWriting(nil)
	}
	if !w.villagers[1].CanWrite {
		t.Fatal("the pupil cannot write after two mornings and 24 days at home")
	}
}

func TestSchoolTeachesJobAfterWriting(t *testing.T) {
	w := schoolMorningWorld(t, 250) // an old teacher: no care penalty
	w.villagers[1].CanWrite = true
	w.villagers[1].person.Likes = "farmer" // the job the child likes best
	w.villagers[0].person.Work[0] = 600    // the teacher knows farming well (level 2)
	if got := w.level(w.villagers[0].person.Work[0]); got != skilled {
		t.Fatalf("teacher farming level %d, want skilled (%d)", got, skilled)
	}
	w.villagers[0].wasTeacher = true
	standCounts(w, 0, 12)
	standCounts(w, 1, 12)
	w.schoolMorningTurn()
	want := min(600, 2*w.Rule("teach_work")*skilled*(5+5)/10)
	if got := w.villagers[1].person.Work[0]; got != want {
		t.Fatalf("child farming %d after one school morning, want %d (twice a parent day)", got, want)
	}
	if got := w.villagers[1].writeDays; got != 0 {
		t.Fatalf("a writing child gained writeDays %d at school", got)
	}
}

func TestNoSchoolWhenShortOrBurning(t *testing.T) {
	// A short reserve: presence does not count, so no morning.
	w := schoolMorningWorld(t, 100)
	w.village.Food = 0
	if w.schoolOpen() {
		t.Fatal("school is open with no food in store")
	}
	w.villagers[0].wasTeacher = true
	standCounts(w, 0, 12)
	standCounts(w, 1, 12)
	if w.villagers[0].atSchoolTicks != 0 || w.villagers[1].atSchoolTicks != 0 {
		t.Fatal("door ticks counted with a short reserve")
	}
	if taught := w.schoolMorningTurn(); len(taught) != 0 {
		t.Fatal("a morning counted with a short reserve")
	}

	// A building burning: the same.
	w = schoolMorningWorld(t, 100)
	w.fire = &Fire{Kind: "house", X: 0, Y: 0}
	if w.schoolOpen() {
		t.Fatal("school is open while a building burns")
	}
	w.villagers[0].wasTeacher = true
	standCounts(w, 0, 12)
	standCounts(w, 1, 12)
	if taught := w.schoolMorningTurn(); len(taught) != 0 {
		t.Fatal("a morning counted while a building burns")
	}
	// What was learned stays: a morning counted before the fire stands.
	// The fire goes out on the next tick: schoolOpen is settled once a
	// tick, so the next tick sees the school open again.
	w.fire = nil
	w.tick++
	w.villagers[0].wasTeacher = true
	standCounts(w, 0, 12)
	standCounts(w, 1, 12)
	if taught := w.schoolMorningTurn(); !taught[1] {
		t.Fatal("a morning does not count once the fire is out")
	}
}
