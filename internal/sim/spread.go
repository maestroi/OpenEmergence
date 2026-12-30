package sim

import (
	"fmt"
	"hash/fnv"
)

// Spread day (rule `spread_day`, spread_max). Each person keeps a fixed
// shift, drawn from the world's seed and the person's name alone — never
// from the random stream other things use, so a world with the rule off
// is exactly the old game. The shift moves waking, bedtime, the clock
// meals and the morning choice by the same amount, so nobody sleeps
// less or more than before. Most people sit near the middle; the draw
// is the sum of two uniforms, a triangle peaked at zero. School keeps
// its hours (shift.go, school.go), as do evening company choices, and
// a child follows the first parent it lives with.

func (w *World) spreadOn() bool { return w.shiftsOn() && w.Rule("spread_day") == 1 }

// spreadRaw is a name's shift in [-spread_max, spread_max], from the seed
// and the name alone.
func (w *World) spreadRaw(name string) int {
	lim := w.Rule("spread_max")
	if lim <= 0 {
		return 0
	}
	h := fnv.New64a()
	fmt.Fprintf(h, "%d:%s:spread", w.seed, name)
	s := h.Sum64()
	// splitmix64 finaliser, twice: two independent uniforms in [0,1).
	next := func() float64 {
		s = (s ^ (s >> 30)) * 0xbf58476d1ce4e5b9
		s = (s ^ (s >> 27)) * 0x94d049bb133111eb
		s ^= s >> 31
		return float64(s>>11) / float64(1<<53)
	}
	x := float64(lim) * (next() + next() - 1)
	if x >= 0 {
		return max(0, min(lim, int(x+0.5)))
	}
	return max(-lim, min(0, int(x-0.5)))
}

// ShiftOf is villager i's fixed shift in ticks, negative for an early
// bird and positive for a late riser. A child follows its first
// recorded parent; school participants keep the common hour.
func (w *World) ShiftOf(i int) int {
	if !w.spreadOn() {
		return 0
	}
	v := &w.villagers[i]
	if w.schoolMorningParticipant(i) {
		return 0
	}
	if v.IsChild {
		for _, p := range v.shift.Parents {
			if p > 0 {
				return w.spreadRaw(w.villagers[p-1].Name)
			}
		}
	}
	return w.spreadRaw(v.Name)
}

// spreadNight reports night for villager i with its bedtime and waking
// moved by its shift, the length of the night unchanged. School
// participants keep the common night.
func (w *World) spreadNight(i int) bool {
	if !w.spreadOn() || w.schoolMorningParticipant(i) {
		return w.IsNight()
	}
	bed, wake := 132+w.ShiftOf(i), 36+w.ShiftOf(i)
	return (w.tick%DayTicks-bed+DayTicks)%DayTicks < (wake-bed+DayTicks)%DayTicks
}

// DayTrait is the few words the panel shows for a spread-out person:
// "an early bird" or "a late riser", "" near the middle or with the
// rule off. The line is half the largest spread, at least one tick.
func (w *World) DayTrait(i int) string {
	if !w.spreadOn() {
		return ""
	}
	if s := w.ShiftOf(i); s <= -max(1, w.Rule("spread_max")/2) {
		return "an early bird"
	} else if s >= max(1, w.Rule("spread_max")/2) {
		return "a late riser"
	}
	return ""
}

// hashSpread adds the rule's values and every person's shift to the
// state hash. It runs only with the rule on, so a world with it off
// keeps the hash from before this rule.
func (w *World) hashSpread(h *quickHash) {
	putInt(h, int64(w.Rule("spread_day")))
	putInt(h, int64(w.Rule("spread_max")))
	for i := range w.villagers {
		putInt(h, int64(w.ShiftOf(i)))
	}
}
