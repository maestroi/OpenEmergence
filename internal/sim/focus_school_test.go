package sim

import (
	"strings"
	"testing"
)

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
