package sim

// town_metrics_test.go — goal-7 M6 (PLAN M6): the metrics rows carry the
// village's stage name and the stone brought into the store each day
// (GOAL outcome 1: "stone still comes into the store between day 100 and
// day 150" is read from `run --metrics`).

import "testing"

func TestMetricsRowsCarryStageAndStoneIn(t *testing.T) {
	w := NewWorld(1)
	w.Rules().Set("layout", 0)          // the store is open on every side
	w.Rules().Set("hunger_per_tick", 0) // no routine eat disturbs the day
	// Stand beside the storehouse footprint (the m1b scan) and deposit 5
	// stone — the one thing that brings stone into the store here.
	bx, by, found := -1, -1, false
scan:
	for dy := -1; dy <= 2 && !found; dy++ {
		for dx := -1; dx <= 2 && !found; dx++ {
			x, y := w.Buildings()[0].X+dx, w.Buildings()[0].Y+dy
			if x < 0 || y < 0 || x >= MapSize || y >= MapSize || !w.passable(x, y) {
				continue
			}
			b := w.Buildings()[0]
			if x >= b.X && x <= b.X+1 && y >= b.Y && y <= b.Y+1 {
				continue // the footprint itself
			}
			for _, d := range dirs {
				if nx, ny := x+d[0], y+d[1]; nx >= b.X && nx <= b.X+1 && ny >= b.Y && ny <= b.Y+1 {
					bx, by, found = x, y, true
					break scan
				}
			}
		}
	}
	if !found {
		t.Fatal("no passable tile beside the storehouse")
	}
	v := stand(w, by*MapSize+bx)
	v.CarryStone = 5
	if !decide(w, "deposit") {
		t.Fatal("deposit beside the storehouse was refused")
	}
	// The shift haul is the other way stone enters the store (shift.go's put):
	// a quarrier's load goes in beside the storehouse without a deposit
	// decision.
	v.CarryStone = 3
	if act := w.haul(0); act != "deposit" {
		t.Fatalf("haul beside the storehouse acted %q, want deposit", act)
	}
	for k := 0; k < DayTicks; k++ {
		w.Tick()
	}
	// rows[0] is the completed day 0 (the day under way rides along after it).
	last := w.DayStats()[0]
	if last.Day != 0 {
		t.Fatalf("first row is day %d, want 0", last.Day)
	}
	if last.StoneIn != 8 {
		t.Errorf("the day row carries %d stone in, want 8 (5 deposited + 3 hauled)", last.StoneIn)
	}
	if last.Stage != "wooden camp" {
		t.Errorf("the day row stage is %q, want %q", last.Stage, "wooden camp")
	}
	// The counter is the day's: a day without a deposit carries 0.
	for k := 0; k < DayTicks; k++ {
		w.Tick()
	}
	rows := w.DayStats()
	last = rows[len(rows)-2] // the completed day 1
	if last.Day != 1 {
		t.Fatalf("row is day %d, want 1", last.Day)
	}
	if last.StoneIn != 0 {
		t.Errorf("the second day row carries %d stone in, want 0", last.StoneIn)
	}
	// The stage rides the world's stage.
	w.stage = 2
	for k := 0; k < DayTicks; k++ {
		w.Tick()
	}
	rows = w.DayStats()
	last = rows[len(rows)-2] // the completed day 2
	if last.Day != 2 {
		t.Fatalf("row is day %d, want 2", last.Day)
	}
	if last.Stage != "town" {
		t.Errorf("the day row stage is %q with the world at the town stage, want %q", last.Stage, "town")
	}
}
