package sim

// M1b-2 (GOAL "When the model is asked" / "Routine"): a daytime nap ends
// when energy has recovered (EnergyWakeAt=30), and a villager that wakes
// after 06:00 gets a fresh day plan — the ask rules' waking clause.

import "testing"

// TestAskRulesWake pins GOAL's waking clause: a villager that naps during
// the day (energy below 15) wakes when its energy recovers, and the
// waking villager is asked a day plan.
func TestAskRulesWake(t *testing.T) {
	w := NewWorldScaled(1, 10, 1) // goal-2 ask goldens ride the 10-villager world (stock is 20 per GOAL-4)
	b := &recordBrain{}
	w.SetBrain(b)
	spreadVillagers(w)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world the GOAL ask rules were written for
	tickTo(w, 36)              // 06:00: the spawn + morning asks already happened
	if b.asked != 20 {
		t.Fatalf("want 20 asks through 06:00, got %d", b.asked)
	}
	w.villagers[0].Energy = 10 // a daytime nap starts (routine: energy below 15)
	tickTo(w, 44)              // 10 + 3*7 = 31 >= EnergyWakeAt
	if w.villagers[0].Sleeping {
		t.Fatal("a daytime nap must end when energy recovers (GOAL: sleep while energy is below 15)")
	}
	if b.asked == 20 {
		t.Error("a villager that wakes after 06:00 must be asked a day plan (GOAL: at 06:00, or when a villager wakes after it)")
	}
}
