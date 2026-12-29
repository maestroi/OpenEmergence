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
