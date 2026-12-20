package sim

// SupplyLedger is one game day of a world's resource books (T1 load test):
// what every resource source supplies against what the villagers demand, in
// food units (one berry = one food item, one ripe field tile = HarvestFood
// food). Demand is hunger: every villager gains 1 hunger per tick for
// DayTicks ticks and eating one food item relieves EatRelief, so a villager
// needs DayTicks/EatRelief food per game day.
type SupplyLedger struct {
	Villagers   int
	Scale       float64
	BushSupply  int     // berries per game day: every bush regrows one berry per BushRegrowEvery
	FieldSupply int     // food per game day: every tile yields HarvestFood per CropRipeTicks dry ticks
	Demand      float64 // food per game day the villagers eat
}

// NewSupplyLedger computes the ledger of the scaled world the load-test
// knobs build (scale 0 or less means the stock scale 1). The counts come
// from a real NewWorldScaled, so the ledger tracks the engine, not a copy of
// its formulas.
func NewSupplyLedger(villagers int, f float64) SupplyLedger {
	if f <= 0 {
		f = 1
	}
	w := NewWorldScaled(1, villagers, f)
	regrow := w.BushRegrowEvery() // ticks per berry per bush (36/f)
	l := SupplyLedger{
		Villagers:  villagers,
		Scale:      f,
		BushSupply: len(w.Bushes()) * DayTicks / regrow,
		// A tile ripens in CropRipeTicks dry ticks and gives HarvestFood, so
		// per game day it yields HarvestFood·DayTicks/CropRipeTicks food
		// (2·144/288 = 1 at the stock scale, rain doubling the rate).
		FieldSupply: len(w.Field()) * HarvestFood * DayTicks / CropRipeTicks,
		Demand:      float64(villagers) * float64(DayTicks) / float64(EatRelief),
	}
	return l
}
