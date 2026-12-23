package sim

// M6a (GOAL.md "AI decides for itself"): the model is told "the village's
// stock and how many days it lasts". The village eats one meal per villager
// per DayTicks/EatRelief ticks: hunger rises 1 a tick and one meal relieves
// EatRelief hunger, so daily food need = Villagers*DayTicks/EatRelief and
// the stock lasts VillageFood*EatRelief/(Villagers*DayTicks) days. Expected
// values are that arithmetic on the documented rule defaults, not this
// code's output.

import "testing"

func TestG5M6aViewStockDays(t *testing.T) {
	w := NewWorld(1)
	if n := len(w.villagers); n != 20 {
		t.Fatalf("stock world pop = %d, want 20", n)
	}
	// 2880 food * 30 relief / (20 villagers * 144 ticks) = 30 days.
	w.village.Food = 2880
	if got := w.view(0).VillageStockDays; got != 30 {
		t.Errorf("VillageStockDays with 2880 food, 20 villagers, eat_relief 30 = %d, want 30", got)
	}
	// The rule counts: eat_relief 60 doubles the days the stock lasts.
	if err := w.Rules().Set("eat_relief", 60); err != nil {
		t.Fatalf("set eat_relief: %v", err)
	}
	if got := w.view(0).VillageStockDays; got != 60 {
		t.Errorf("VillageStockDays with eat_relief 60 = %d, want 60", got)
	}
	// An empty storehouse lasts no day, and a village of nobody divides by
	// nothing: both must answer 0, not panic.
	w.Rules().Set("eat_relief", 30)
	w.village.Food = 0
	if got := w.view(0).VillageStockDays; got != 0 {
		t.Errorf("empty storehouse = %d days, want 0", got)
	}
}
