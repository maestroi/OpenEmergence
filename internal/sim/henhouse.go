package sim

// henhouse.go — goal-8 "living nature" (GOAL "Henhouse"): the stone village's
// hens. A finished henhouse starts with 2 hens; once a day, at the turn of the
// day and in the order of the buildings, each finished henhouse with at least
// 1 day of food in store feeds its hens Hens*hen_feed/10 food (rounded up)
// from village.Food, lays Hens*hen_eggs eggs (at most HenEggCap lying), and
// every hen_days days gains one hen up to hen_max. With too little in store
// nobody is fed, nothing is laid and one hen is slaughtered for hen_meat food
// into the store as far as there is room; a henhouse without hens gets 2 new
// ones with food for 3 days. The store never goes below 0. Foragers fetch the
// lying eggs before the berries (shift.go forage, choiceView). Everything asks
// natureOn() first.

// HenEggCap is the most eggs that lie ready in one henhouse.
const HenEggCap = 40

// henDay runs the henhouses once a day, at the turn of the day, in the order
// of the buildings (GOAL "Henhouse").
func (w *World) henDay() {
	if !w.natureOn() {
		return
	}
	for i := range w.buildings {
		b := &w.buildings[i]
		if b.Kind != "henhouse" || !usable(*b) || b.Task != "" {
			continue
		}
		if b.Hens <= 0 { // a henhouse without hens gets 2 new ones with food for 3 days
			if w.foodReserve(w.Survivors()) >= 30 {
				b.Hens = 2
			}
			continue
		}
		need := (b.Hens*w.Rule("hen_feed") + 9) / 10 // rounded up, in tenths of a hen
		if w.foodReserve(w.Survivors()) >= 10 && w.village.Food >= need {
			w.village.Food -= need // the store never goes below 0
			b.Eggs = min(b.Eggs+b.Hens*w.Rule("hen_eggs"), HenEggCap)
			if d := w.tick / DayTicks; w.Rule("hen_days") > 0 && d > 0 && d%w.Rule("hen_days") == 0 && b.Hens < w.Rule("hen_max") {
				b.Hens++
			}
			continue
		}
		// too little in store: nobody is fed, nothing is laid, and one hen is
		// slaughtered for hen_meat food into the store as far as there is room
		b.Hens--
		w.henSlain++ // goal-8 M7: the feed tells of the first, read from the world
		if w.henSlain == 1 {
			w.say("The first hen is slaughtered in the hungry time.")
		}
		if room := w.villageFree(); room > 0 {
			w.village.Food += min(w.Rule("hen_meat"), room)
		}
	}
}

// eggHenhouse is the finished henhouse a forager fetches eggs from, in the
// order of the buildings: one with 5 eggs or more lying, or with 1 or more
// when no bush holds berries (GOAL "Henhouse": the foragers fetch the eggs).
func (w *World) eggHenhouse() (int, bool) {
	if !w.natureOn() {
		return -1, false
	}
	berries := 0
	for _, b := range w.bushes {
		berries += b.Berries
	}
	for i, b := range w.buildings {
		if b.Kind != "henhouse" || !usable(b) || b.Task != "" || b.Eggs <= 0 {
			continue
		}
		if b.Eggs >= 5 || berries == 0 {
			return i, true
		}
	}
	return -1, false
}
