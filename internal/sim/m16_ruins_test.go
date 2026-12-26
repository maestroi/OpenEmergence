package sim

import "testing"

// TestM16RuinMetrics pins goal-9 M16: the day rows carry the ruins standing
// and the age of the oldest one, so the well yardstick can require that no
// village ends 400 days with a ruin older than 40 days.
func TestM16RuinMetrics(t *testing.T) {
	w := hamlet(t, 20, 1)
	// Two standing ruins of different age and one whole house beside them.
	w.buildings = append(w.buildings,
		Building{Kind: "house", X: 44, Y: 20, Done: true, Work: 12},
		Building{Kind: "house", X: 48, Y: 20, Done: false, Task: "ruin", Ruined: w.tick - 5*DayTicks},
		Building{Kind: "house", X: 52, Y: 20, Done: false, Task: "ruin", Ruined: w.tick - 30*DayTicks})
	row := w.daySnapshot(w.tick / DayTicks)
	if row.Ruins != 2 {
		t.Errorf("the day row holds %d ruins, want 2 (the whole house does not count)", row.Ruins)
	}
	if row.OldestRuin != 30 {
		t.Errorf("the day row holds the oldest ruin at %d days, want 30", row.OldestRuin)
	}
	// A village with no ruin carries neither number.
	w2 := hamlet(t, 20, 1)
	row2 := w2.daySnapshot(w2.tick / DayTicks)
	if row2.Ruins != 0 || row2.OldestRuin != 0 {
		t.Errorf("a ruinless village holds ruins %d oldest %d, want 0 and 0", row2.Ruins, row2.OldestRuin)
	}
}
