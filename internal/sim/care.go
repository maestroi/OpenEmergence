package sim

import "slices"

// Care: people live long, and those who cannot do a full day's work
// cost the village something. A small child has to be looked after: by a
// grandparent who is old, else by its parents, and that time is not worked. An
// older child picks berries and carries a little. The old work less, and teach
// their grandchildren. A couple with its hands full waits for the next child.
// Without `shifts` there is none of this.

const (
	helpEvery = 4  // an older child does something useful every so many ticks
	mostCare  = 90 // % of its work at most that somebody misses
	handsFull = 2  // small children a couple has at most, without a grandparent
	// A childhood is long, so a child learns this many times slower a day than a
	// grown-up would from the same teacher.
	fromParent = 8
	fromOld    = 3
)

// childDays is how long a childhood is: at most a quarter of a
// life, or a village that is given short lives dies before anybody is grown up.
func (w *World) childDays() int {
	days, life := w.ruleAt(ruleChildDays), w.ruleAt(ruleLife)
	if w.shiftsOn() && life > 0 {
		return min(days, max(1, life/4))
	}
	return days
}

// Small reports whether villager c is a child that has to be looked after: the
// first half of its childhood.
func (w *World) Small(c int) bool {
	v := &w.villagers[c]
	return w.shiftsOn() && !v.Dead && v.IsChild && 2*(w.tick-v.bornTick) < w.childDays()*DayTicks
}

// appetite is what villager i gets hungrier in this tick: a small child eats half.
func (w *World) appetite(i int) int {
	if w.tick%2 == 1 && w.Small(i) {
		return 0
	}
	if w.villagers[i].inventor.Fed && w.tick%8 == 3 { // inventions.go: bread from a better oven
		return 0
	}
	return w.ruleAt(ruleHungerTick)
}

// carers are those who look after child c and share the time it takes: its old
// grandparents, else its parents, else all the old, else every adult.
func (w *World) carers(c int) []int {
	parents := w.villagers[c].shift.Parents
	near := make([]int, 0, 6) // its grandparents and parents, in order: nearly always one of them does it
	for _, p := range parents {
		if p > 0 {
			near = append(append(near, p), w.villagers[p-1].shift.Parents[:]...)
		}
	}
	slices.Sort(near)
	near = slices.Compact(near)
	for _, old := range []bool{true, false} {
		var out []int
		for _, p := range near {
			if p == 0 {
				continue
			}
			v := &w.villagers[p-1]
			if fits := old && w.Old(p-1) && w.grandparent(p-1, c) || !old && slices.Contains(parents[:], p); fits && !v.Dead && !v.IsChild {
				out = append(out, p-1)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	for _, fits := range []func(i int) bool{w.Old, func(int) bool { return true }} {
		var out []int
		for i := range w.villagers {
			if v := &w.villagers[i]; !v.Dead && !v.IsChild && fits(i) {
				out = append(out, i)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return nil
}

func (w *World) grandparent(i, c int) bool {
	return slices.ContainsFunc(w.villagers[c].shift.Parents[:], func(p int) bool {
		return p > 0 && slices.Contains(w.villagers[p-1].shift.Parents[:], i+1)
	})
}

// Care is the small children villager i looks after, and the share of its work
// in % that it misses for them.
func (w *World) Care(i int) (kids []int, share int) {
	if !w.shiftsOn() || w.villagers[i].Dead || w.villagers[i].IsChild {
		return nil, 0
	}
	for c := range w.villagers {
		if !w.Small(c) {
			continue
		}
		if by := w.carers(c); slices.Contains(by, i) {
			kids, share = append(kids, c), share+w.Rule("care_time")/len(by)
		}
	}
	return kids, share
}

// missing is the share of its work in % that villager i does not do: the
// children it looks after, and its age. In need everybody works as hard as they can.
func (w *World) missing(i int) int {
	if !w.shiftsOn() || w.need() {
		return 0
	}
	_, share := w.Care(i)
	if w.Old(i) {
		share += 100 - w.Rule("old_work")
	}
	return min(mostCare, share)
}

// need reports whether the food in store is short.
func (w *World) need() bool { return w.foodReserve(w.Survivors()) < w.Rule("birth_reserve") }

// pause takes the time villager i does not work, one tick at a time: Person.Spare
// goes below 0 with what it misses. "" when it works on.
func (w *World) pause(i int) string {
	p := &w.villagers[i].person
	if !w.shiftsOn() || p.Spare > -100 || w.need() {
		return ""
	}
	p.Spare += 100
	if kids, _ := w.Care(i); len(kids) > 0 {
		w.villagers[i].Action = "care"
		return "care"
	}
	w.villagers[i].Action = "idle"
	return "rest"
}

// helps is a tick of an older child in the daytime: it picks berries near by and
// brings them in, slowly. "" while it plays or walks.
func (w *World) helps(i int) string {
	v := &w.villagers[i]
	if !w.shiftsOn() || w.Small(i) || w.tick%DayTicks >= w.Rule("evening_at") || (w.tick+i)%helpEvery != 0 {
		return ""
	}
	if act := w.forage(i, 5, ""); act != "" || len(v.path) > 0 {
		return act
	}
	if v.carryTotal() > 0 {
		return w.haul(i)
	}
	return ""
}

// busyHome reports whether the couple i and j cannot look after one more child.
func (w *World) busyHome(i, j int) bool {
	if !w.shiftsOn() {
		return false
	}
	n := 0
	for c := range w.villagers {
		if p := w.villagers[c].shift.Parents; w.Small(c) && (slices.Contains(p[:], i+1) || slices.Contains(p[:], j+1)) {
			if !slices.ContainsFunc(w.carers(c), func(k int) bool { return k != i && k != j }) {
				n++
			}
		}
	}
	return n >= handsFull
}

// careReserve is the food in store, in tenths of a day, that a birth takes on top
// of the rest: the more small children there are for those who work, the more.
func (w *World) careReserve() int {
	if !w.shiftsOn() {
		return 0
	}
	small, workers := 0, 0
	for i := range w.villagers {
		if v := &w.villagers[i]; w.Small(i) {
			small++
		} else if !v.Dead && !v.IsChild && !w.Old(i) {
			workers++
		}
	}
	return w.Rule("care_food") * small / max(1, workers)
}

// mentor is the old grandparent child c learns from, the one who knows most of a
// job; -1 when there is none.
func (w *World) mentor(c int) int {
	best, most := -1, 0
	for i := range w.villagers {
		if v := &w.villagers[i]; !v.Dead && w.Old(i) && w.grandparent(i, c) {
			if m := slices.Max(v.person.Work[:]); w.level(m) > 0 && m > most {
				best, most = i, m
			}
		}
	}
	return best
}
