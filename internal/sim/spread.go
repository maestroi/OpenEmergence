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
// a child follows a parent it lives with (underlyingShift). Questions are also
// capped at five a tick (shift.go choices), the rest staying due.

func (w *World) spreadOn() bool { return w.shiftsOn() && w.ruleAt(ruleSpreadDay) == 1 }

// spreadMax is the Rule("spread_max") value; spreadRaw memoises by it.
func (w *World) spreadMax() int { return w.ruleAt(ruleSpreadMax) }

// spreadRaw is a name's shift in [-spread_max, spread_max], from the seed
// and the name alone.
func (w *World) spreadRaw(name string) int {
	lim := w.spreadMax()
	if lim <= 0 {
		return 0
	}
	if w.spreadMemo != nil && w.spreadMemoMax == lim {
		if s, ok := w.spreadMemo[name]; ok {
			return s
		}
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
	out := max(-lim, min(lim, int(x+0.5)))
	if x < 0 {
		out = max(-lim, min(0, int(x-0.5)))
	}
	if w.spreadMemo == nil || w.spreadMemoMax != lim {
		w.spreadMemo, w.spreadMemoMax = map[string]int{}, lim
	}
	w.spreadMemo[name] = out
	return out
}

// ShiftOf is villager i's fixed shift in ticks, negative for an early
// bird and positive for a late riser. School participants keep the
// common hour in the morning window; every other hour it is the
// underlying shift, which DayTrait reads so the trait never flickers.
func (w *World) ShiftOf(i int) int {
	if !w.spreadOn() {
		return 0
	}
	if tod := w.tick % DayTicks; tod >= schoolWalkStart && tod < schoolMorningEnd && w.schoolMorningParticipant(i) {
		return 0
	}
	return w.underlyingShift(i)
}

// underlyingShift is i's shift apart from the school-morning exception:
// a child follows the first parent it lives with — alive, in the same
// house (Home >= 0) — else the first grown-up living in its own house,
// else its own name's shift. A grown-up always uses its own name's
// shift, so growing up can move its hours to the shift its name draws.
func (w *World) underlyingShift(i int) int {
	v := &w.villagers[i]
	if v.IsChild {
		for _, p := range v.shift.Parents {
			if p > 0 && p-1 != i {
				if o := &w.villagers[p-1]; !o.Dead && o.Home >= 0 && o.Home == v.Home {
					return w.spreadRaw(o.Name)
				}
			}
		}
		if v.Home >= 0 {
			for j := range w.villagers {
				if o := &w.villagers[j]; j != i && !o.Dead && !o.IsChild && o.Home == v.Home {
					return w.spreadRaw(o.Name)
				}
			}
		}
	}
	return w.spreadRaw(v.Name)
}

// spreadExtra is a per-person, per-slot offset in [0,n) ticks, drawn
// from the seed, the name and the slot alone. The morning and evening
// asks take it on top of the person's shift, so the ask hour is a sum
// of two independent draws and does not clump where the shift peaks.
func (w *World) spreadExtra(i int, slot string, n int) int {
	if !w.spreadOn() || n <= 0 {
		return 0
	}
	// A pure draw from seed, name and slot: cache it, or eveningStagger
	// would hash it for every villager on every tick.
	key := w.villagers[i].Name + "\x00" + slot
	if s, ok := w.spreadAskMemo[key]; ok {
		return int(s % uint64(n))
	}
	h := fnv.New64a()
	fmt.Fprintf(h, "%d:%s:%s:ask", w.seed, w.villagers[i].Name, slot)
	s := h.Sum64()
	s = (s ^ (s >> 30)) * 0xbf58476d1ce4e5b9
	s = (s ^ (s >> 27)) * 0x94d049bb133111eb
	s ^= s >> 31
	if w.spreadAskMemo == nil {
		w.spreadAskMemo = map[string]uint64{}
	}
	w.spreadAskMemo[key] = s
	return int(s % uint64(n))
}

// spreadNight reports night for villager i with its bedtime and waking
// moved by its shift, the length of the night unchanged. School
// participants keep the common night, and so do pupils and possible
// teachers before the walk: a late parent's hour must not cost a
// pupil the breakfast window or the morning.
func (w *World) spreadNight(i int) bool {
	if !w.spreadOn() {
		return w.IsNight()
	}
	if tod := w.tick % DayTicks; tod >= schoolWalkStart && tod < schoolMorningEnd && w.schoolMorningParticipant(i) {
		return w.IsNight()
	}
	// The common-night exception can only matter near the bed/wake
	// hours, where a shift flips night; elsewhere the shifted and
	// common nights agree, and pupils() scans everybody.
	tod := w.tick % DayTicks
	lim := w.spreadMax()
	if d := tod - 36; d < -lim || d > lim {
		if d := tod - 132; d < -lim || d > lim {
			return w.IsNight() // shifted and common nights agree here
		}
	}
	v := &w.villagers[i]
	if (w.olderChild(i) || !v.IsChild && v.CanWrite) && w.teacherOn() && (v.IsChild || w.pupils() > 0) {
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
	// The underlying shift, not ShiftOf: the school morning zeroes the
	// latter for participants, and a trait must be the same at every hour.
	if s := w.underlyingShift(i); s <= -max(1, w.spreadMax()/2) {
		return "an early bird"
	} else if s >= max(1, w.spreadMax()/2) {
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
