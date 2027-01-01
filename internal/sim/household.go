package sim

// Households (part of the rule `shifts`): two friends become a couple, a couple
// gets a house of its own, and a couple with room and a fed village has a child.

import (
	"fmt"
	"hash/fnv"
	"slices"
)

// pairWarmth is what one talk does to the score of two people, fixed by the
// seed: most warm slowly, some quickly, a few not at all.
func (w *World) pairWarmth(a, b string) int {
	h := fnv.New64a()
	fmt.Fprintf(h, "%d:%s:%s", w.seed, min(a, b), max(a, b))
	switch n := h.Sum64() % 20; {
	case n < 3:
		return -2
	case n < 10:
		return 2
	case n < 17:
		return 4
	}
	return 7
}

// couldPair reports whether i and j are two single adults who are not parent
// and child or brother and sister.
func (w *World) couldPair(i, j int) bool {
	a, b := &w.villagers[i], &w.villagers[j]
	if i == j || a.Dead || b.Dead || a.IsChild || b.IsChild || a.shift.Partner > 0 || b.shift.Partner > 0 ||
		slices.Contains(a.shift.Parents[:], j+1) || slices.Contains(b.shift.Parents[:], i+1) || !w.suits(i, j) {
		return false
	}
	for _, p := range a.shift.Parents {
		if p > 0 && slices.Contains(b.shift.Parents[:], p) {
			return false
		}
	}
	return true
}

// livesIn counts the people of a house, couplesIn its couples.
func (w *World) livesIn(home int) int {
	n := 0
	for i := range w.villagers {
		if v := &w.villagers[i]; !v.Dead && v.Home == home {
			n++
		}
	}
	return n
}

func (w *World) couplesIn(home int) int {
	n := 0
	for i := range w.villagers {
		if v := &w.villagers[i]; !v.Dead && v.Home == home && v.shift.Partner > i+1 {
			n++
		}
	}
	return n
}

// room is how many people house h holds: one per bed and one more, because a
// couple shares a bed.
func (w *World) room(h int) int { return w.Rule("house_beds") + 1 + w.buildings[h].made().beds }

// couplesFit is how many couples house h is for.
func (w *World) couplesFit(h int) int { return max(1, w.buildings[h].made().couples) }

// house returns the emptiest finished house with that many places left that
// fits, -1 when there is none.
func (w *World) house(places int, fits func(home int) bool) int {
	best, fewest := -1, 0
	for h, b := range w.buildings {
		if b.Kind != "house" || !usable(b) {
			continue
		}
		if n := w.livesIn(h); (best < 0 || n < fewest) && w.room(h)-n >= places && (fits == nil || fits(h)) {
			best, fewest = h, n
		}
	}
	return best
}

// ownHouse is a house for the family of couple i: one that stands empty, else
// one that is made for more couples and has the room. -1 when there is none.
func (w *World) ownHouse(i int) int {
	if h := w.house(1, func(h int) bool { return w.livesIn(h) == 0 }); h >= 0 {
		return h
	}
	family := 2
	for k := range w.villagers {
		if c := &w.villagers[k]; !c.Dead && c.IsChild && slices.Contains(c.shift.Parents[:], i+1) {
			family++
		}
	}
	return w.house(family, func(h int) bool { return w.couplesFit(h) > 1 && w.couplesIn(h) < w.couplesFit(h) })
}

// homesShort reports whether the village needs another house: a couple has
// none of its own and none stands empty, or fewer than two places are free.
func (w *World) homesShort() bool {
	for i := range w.villagers {
		v := &w.villagers[i]
		if !v.Dead && v.shift.Partner > i+1 && (v.Home < 0 || w.couplesIn(v.Home) > w.couplesFit(v.Home) || w.livesIn(v.Home) >= w.room(v.Home)) {
			return w.ownHouse(i) < 0
		}
	}
	free := 0
	for h, b := range w.buildings {
		if b.Kind == "house" && b.Done {
			free += max(0, w.room(h)-w.livesIn(h))
		}
	}
	return free < 2
}

// households is the day's turn: children grow up, couples form, everybody gets
// a home and children are born.
func (w *World) households() []Event {
	var events []Event
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead {
			v.Home = -1
			continue
		}
		if p := v.shift.Partner; p > 0 && w.villagers[p-1].Dead {
			v.shift.Partner, v.since = 0, w.tick
		}
		if v.IsChild && w.tick-v.bornTick >= w.childDays()*DayTicks {
			v.IsChild = false
			if w.shiftsOn() {
				w.say("%s is grown up and starts to work.", v.Name)
			}
		}
	}
	for { // the warmest pair first
		warm, a, b := 0, -1, -1
		for i := range w.villagers {
			for j := i + 1; j < len(w.villagers); j++ {
				if m := min(w.Relation(i, j), w.Relation(j, i)); m > warm && m >= max(w.asks(i), w.asks(j)) && w.couldPair(i, j) {
					warm, a, b = m, i, j
				}
			}
		}
		if a < 0 {
			break
		}
		va, vb := &w.villagers[a], &w.villagers[b]
		va.shift.Partner, vb.shift.Partner = b+1, a+1
		ev := Event{Tick: w.tick, Villager: va.Name, Action: "couple", Reason: fmt.Sprintf("%s and %s are a couple", va.Name, vb.Name)}
		w.pushFeed(ev)
		events = append(events, ev)
	}
	w.clearGraves()
	w.assignHomes()
	w.planMoves()       // ownplans.go: a "live near" plan moves into a free place
	missing := noCouple // for a birth today
	for i, n := 0, len(w.villagers); i < n; i++ {
		v := &w.villagers[i]
		j := v.shift.Partner - 1
		if v.Dead || j < i || !w.parentAge(i) || !w.parentAge(j) {
			continue
		}
		if v.Home < 0 || v.Home != w.villagers[j].Home || w.livesIn(v.Home) >= w.room(v.Home) {
			missing = max(missing, noRoom)
			continue
		}
		last, all := max(v.shift.LastKid, w.villagers[j].shift.LastKid), w.Survivors()
		if last > 0 && w.tick-last < w.birthGap(all) || w.busyHome(i, j) {
			missing = max(missing, tooSoon)
			continue
		}
		if all >= w.peopleMax() {
			missing = noPlace
			break
		} else if w.foodReserve(all) < w.birthReserve() {
			missing = noFood
			break
		}
		v.shift.LastKid, w.villagers[j].shift.LastKid = w.tick, w.tick
		home := v.Home
		ev := w.birth(home, i, j) // moves w.villagers: v is stale from here
		events = append(events, ev)
		kid := &w.villagers[w.villagerByName(ev.Villager)]
		kid.Home, kid.shift.Parents = home, [2]int{i + 1, j + 1}
	}
	w.tally(func(s *SeasonStat) {
		if s.Born += w.birthDay; w.birthDay == 0 {
			s.No[missing]++
		}
	})
	return events
}

// assignHomes houses by household: partners together, couples apart from other
// couples, children with their parents, single adults where there is room.
func (w *World) assignHomes() {
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead || v.shift.Partner <= i+1 {
			continue
		}
		m := &w.villagers[v.shift.Partner-1]
		if v.Home >= 0 && v.Home == m.Home {
			continue
		}
		if h := w.house(2, nil); h >= 0 {
			v.Home, m.Home = h, h
		} else if v.Home >= 0 && w.livesIn(v.Home) < w.room(v.Home) {
			m.Home = v.Home
		} else if m.Home >= 0 && w.livesIn(m.Home) < w.room(m.Home) {
			v.Home = m.Home
		}
	}
	noCouple := func(h int) bool { return w.couplesIn(h) == 0 }
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead || v.Home < 0 {
			continue
		}
		if old := v.Home; v.shift.Partner > i+1 && w.couplesIn(old) > w.couplesFit(old) { // the couple moves out with its children
			h := w.ownHouse(i)
			if h < 0 {
				continue
			}
			v.Home, w.villagers[v.shift.Partner-1].Home = h, h
			for k := range w.villagers {
				if c := &w.villagers[k]; !c.Dead && c.IsChild && c.Home == old && slices.Contains(c.shift.Parents[:], i+1) {
					c.Home = h
				}
			}
		} else if v.shift.Partner == 0 && !v.IsChild && w.couplesIn(old) > 0 && w.livesIn(old) >= w.room(old) { // a lodger makes room
			if h := w.house(2, noCouple); h >= 0 {
				v.Home = h
			}
		}
	}
	for i := range w.villagers {
		if v := &w.villagers[i]; !v.Dead && v.Home < 0 {
			if v.Home = w.house(1, noCouple); v.Home < 0 {
				v.Home = w.house(1, nil)
			}
		}
	}
}

// Family names villager i's living relatives for the panel.
func (w *World) Family(i int) []string {
	out := []string{}
	add := func(id int, as string) {
		if id > 0 && !w.villagers[id-1].Dead {
			out = append(out, w.villagers[id-1].Name+" ("+as+")")
		}
	}
	s := w.villagers[i].shift
	add(s.Partner, "partner")
	for j := range w.villagers {
		if slices.Contains(w.villagers[j].shift.Parents[:], i+1) {
			add(j+1, "child")
		}
	}
	if w.shiftsOn() {
		return append(out, w.parents(i)...)
	}
	add(s.Parents[0], "parent")
	add(s.Parents[1], "parent")
	return out
}
