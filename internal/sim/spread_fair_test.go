package sim

import "testing"

// countAsks is a Chooser that answers "forager" and counts the asks.
type countAsks struct{ asked map[string]int }

func (a *countAsks) Decide(v VillagerView) (Decision, error) { return Decision{}, nil }

func (a *countAsks) Choose(v ChoiceView) (Choice, error) {
	a.asked[v.Name]++
	return Choice{Do: "forager", Why: "counting", Source: "stub"}, nil
}

// With every adult due every tick and the cap at five a tick, the
// first five villagers on the list must not be the only ones ever
// asked over twenty days: the start of the scan moves, so nobody
// always waits longest. Before the fix this counted 20 days with
// only the first five ever asked.
func TestSpreadChoicesFairOver20Days(t *testing.T) {
	w := NewWorld(1)
	a := &countAsks{asked: map[string]int{}}
	w.SetBrain(a)
	for tick := 0; tick < 20*DayTicks; tick++ {
		w.tick = tick
		for i := range w.villagers {
			if v := &w.villagers[i]; !v.Dead && !v.IsChild {
				v.Sleeping, v.shift.Need, v.shift.Slot = false, true, "morning"
			}
		}
		w.choices()
	}
	lo, hi := -1, 0
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead || v.IsChild {
			continue
		}
		n := a.asked[v.Name]
		if lo < 0 || n < lo {
			lo = n
		}
		if n > hi {
			hi = n
		}
	}
	if lo == 0 {
		t.Fatalf("somebody was never asked in 20 days (asked %d..%d)", lo, hi)
	}
	if hi-lo > 5 {
		t.Fatalf("asks spread %d..%d over 20 days: somebody always waits longest", lo, hi)
	}
}
