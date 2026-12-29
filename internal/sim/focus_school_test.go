package sim

import (
	"strings"
	"testing"
)

// TestSchoolPupilFocusAtSchool — a pupil standing at the school's door
// in the morning has a focus line about being at school, not "playing:
// a child plays" (the child rung used to run before any school rung).
// The same child outside the school morning still plays.
func TestSchoolPupilFocusAtSchool(t *testing.T) {
	w := schoolMorningWorld(t, 100) // pupil 1 at the door, tick = 8:00
	v := &w.villagers[1]
	v.Hunger, v.Energy, v.Action = 0, 100, "school"
	w.tick = 60 // 10:00, inside the school morning
	f := w.Focus(1)
	if f.Short != "school" {
		t.Fatalf("pupil at school: focus short = %q, want %q (full %q)", f.Short, "school", f.Full)
	}
	if !strings.HasPrefix(f.Full, "school: at school, food for ") {
		t.Fatalf("pupil at school: focus full = %q, want %q… in store", f.Full, "school: at school, food for ")
	}
	// After noon the morning is over: the child plays as before.
	w.tick = 80 // 13:20
	if f := w.Focus(1); f.Short != "playing" || !strings.HasPrefix(f.Full, "playing: a child plays, ") {
		t.Fatalf("pupil after noon: focus = %+v, want the playing line", f)
	}
}

// TestSchoolFocusHungryAtSchool — a hungry pupil at the school's door
// and a hungry teacher teaching still get a school line, not the
// hunger errand's "walking to the storehouse": the hunger rung used
// to run before the school rung, so every hungry pupil at school
// (seed 1, day 160, 10:00, all nine) said it. A pupil on the walk to
// the school says it is walking to the school.
func TestSchoolFocusHungryAtSchool(t *testing.T) {
	w := schoolMorningWorld(t, 100) // pupil 1 at the door, tick = 8:00
	v := &w.villagers[1]
	v.Hunger, v.Energy, v.Action = 90, 100, "school"
	w.tick = 60 // 10:00, inside the school morning
	f := w.Focus(1)
	if f.Short != "school" || !strings.HasPrefix(f.Full, "school: at school, food for ") {
		t.Fatalf("hungry pupil at school: focus = %+v, want the school line", f)
	}
	// On the walk to the school, still a school line.
	w.tick = 40 // 06:40
	v.Action = "move_to"
	v.shift.Goal = "school"
	v.X, v.Y = 30, 30
	if f := w.Focus(1); f.Short != "school" || !strings.HasPrefix(f.Full, "school: walking to the school, food for ") {
		t.Fatalf("hungry pupil walking to school: focus = %+v, want the walking-to-school line", f)
	}
	// The teacher, hungry and teaching.
	w = schoolMorningWorld(t, 100)
	tv := &w.villagers[0]
	tv.Hunger, tv.Energy, tv.Action = 90, 100, "teach"
	tv.wasTeacher = true
	tv.shift.Do = "teacher"
	w.tick = 60
	if f := w.Focus(0); f.Short != "teacher" || !strings.HasPrefix(f.Full, "teacher: teaching at the school, food for ") {
		t.Fatalf("hungry teacher: focus = %+v, want the teaching line", f)
	}
}

// TestSchoolTeacherFocusNoWinterSuffix — on a saving day (the first day
// of summer) a teacher's line is just "teaching at the school", never
// "teaching at the school for winter": the winter suffix belongs to
// jobs that bring food in (farmer, forager, fisher), not to teaching
// or to making tools.
func TestSchoolTeacherFocusNoWinterSuffix(t *testing.T) {
	for _, want := range []struct{ job, reason string }{
		{"teacher", "teaching at the school"},
		{"toolmaker", "making tools"},
	} {
		w := schoolHomeWorld(t, 0, 1, 50)
		v := &w.villagers[0]
		v.Hunger, v.Energy = 0, 100
		v.shift.Do = want.job
		w.tick = 10*DayTicks + 60 // first day of summer: saving() is true
		if !w.saving() {
			t.Fatalf("%s: test world is not a saving day", want.job)
		}
		f := w.Focus(0)
		if f.Short != want.job || !strings.HasPrefix(f.Full, want.job+": "+want.reason+", food for ") {
			t.Fatalf("%s: focus = %+v, want %q… in store", want.job, f, want.job+": "+want.reason)
		}
		if strings.Contains(f.Full, "for winter") {
			t.Fatalf("%s: focus %q must not say 'for winter'", want.job, f.Full)
		}
	}
	// A food-gathering job keeps the winter suffix on a saving day.
	w := schoolHomeWorld(t, 0, 1, 50)
	v := &w.villagers[0]
	v.Hunger, v.Energy = 0, 100
	v.shift.Do = "farmer"
	w.tick = 10*DayTicks + 60
	if got := w.Focus(0).Full; !strings.Contains(got, "farmer: harvesting for winter, food for ") {
		t.Fatalf("farmer on a saving day: focus %q, want the 'for winter' line", got)
	}
}

// TestSchoolFocusNamesTeacherAndToolmaker — the panel line names the chosen
// job in GOAL's words for every job, including the two jobReason used to
// miss: a teacher's reason is about teaching at the school, not about
// building a house (the fall-through to the open-sites rung), and a
// toolmaker's is about making tools.
func TestSchoolFocusNamesTeacherAndToolmaker(t *testing.T) {
	for _, want := range []struct{ job, reason string }{
		{"teacher", "teaching at the school"},
		{"toolmaker", "making tools"},
	} {
		w := schoolHomeWorld(t, 0, 1, 50)
		v := &w.villagers[0]
		v.Hunger, v.Energy = 0, 100
		v.shift.Do = want.job
		w.tick = 60 // daytime, after the morning choice
		f := w.Focus(0)
		if f.Short != want.job {
			t.Fatalf("%s: focus short = %q, want %q (full %q)", want.job, f.Short, want.job, f.Full)
		}
		if !strings.HasPrefix(f.Full, want.job+": "+want.reason+", food for ") {
			t.Fatalf("%s: focus full = %q, want %q… in store", want.job, f.Full, want.job+": "+want.reason)
		}
	}
}
