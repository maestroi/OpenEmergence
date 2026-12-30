package sim

import "testing"

// TestSchoolPupilAsleepAtSchool — a pupil must stay awake for the
// morning lesson (08:00-12:00): rest is before 08:00. A pupil asleep
// at the school's door wakes at 08:00 instead of napping to energy 70,
// and a pupil at the door with energy below the routine line stands
// at the door instead of sleeping through the lesson. Seen live on
// seed 1, day 180 at 10:00: a pupil with energy 34 and hunger 68
// asleep at the school, and others on the door row as low as 14.
func TestSchoolPupilAsleepAtSchool(t *testing.T) {
	// Asleep at the door at 10:00 with energy 34: wakes and stays.
	w := breakfastWorld(t, 30)
	v := &w.villagers[1]
	v.X, v.Y, v.Sleeping, v.Energy = 21, 23, true, 34
	w.tick = 60
	w.shiftStep(1)
	if w.villagers[1].Sleeping {
		t.Fatal("a pupil asleep at the school's door stayed asleep at 10:00")
	}
	if !w.atSchoolNow(1) || w.villagers[1].Action != "school" {
		t.Fatalf("a pupil woken at the door is at (%d,%d) doing %q, want at the door doing school",
			w.villagers[1].X, w.villagers[1].Y, w.villagers[1].Action)
	}

	// Awake at the door with energy below the routine line: stands,
	// does not sleep.
	w = breakfastWorld(t, 30)
	v = &w.villagers[1]
	v.X, v.Y, v.Energy = 21, 23, 10
	w.tick = 60
	w.shiftStep(1)
	if w.villagers[1].Sleeping {
		t.Fatal("a pupil at the door with low energy fell asleep at 10:00")
	}
	if w.villagers[1].Action != "school" {
		t.Fatalf("a tired pupil at the door is doing %q, want school", w.villagers[1].Action)
	}

	// Asleep at home at 08:00 with energy below the nap line: rises
	// and walks to school — the rest was before 08:00.
	w = breakfastWorld(t, 30)
	v = &w.villagers[1]
	v.Sleeping, v.Energy = true, 40 // already at its home's door (27,32)
	w.tick = schoolMorningStart
	w.shiftStep(1)
	if w.villagers[1].Sleeping {
		t.Fatal("a pupil asleep at home stayed asleep at 08:00")
	}
	if len(w.villagers[1].path) == 0 || w.villagers[1].shift.Goal != "school" {
		t.Fatalf("a pupil woken at 08:00: path=%d goal=%q, want a walk to school",
			len(w.villagers[1].path), w.villagers[1].shift.Goal)
	}

	// Before 08:00 the same rest is allowed.
	w = breakfastWorld(t, 30)
	v = &w.villagers[1]
	v.X, v.Y, v.Sleeping, v.Energy = 21, 23, true, 34
	w.tick = 40
	w.shiftStep(1)
	if !w.villagers[1].Sleeping {
		t.Fatal("a pupil at the door rose before 08:00; rest belongs before 08:00")
	}

	// The teacher is a morning participant too.
	w = breakfastWorld(t, 30)
	v = &w.villagers[0]
	v.X, v.Y, v.Sleeping, v.Energy = 20, 23, true, 34
	v.wasTeacher, v.bornTick, v.shift.Do = true, -100*DayTicks, "teacher"
	w.tick = 60
	w.shiftStep(0)
	if w.villagers[0].Sleeping {
		t.Fatal("the teacher asleep at the school's door stayed asleep at 10:00")
	}
	if w.villagers[0].Action != "teach" {
		t.Fatalf("a teacher woken at the door is doing %q, want teach", w.villagers[0].Action)
	}
}
