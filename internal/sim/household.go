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

// room is the most a house h can ever hold: one family in a stone house
// (the stone_house_family rule), house_beds + 1 in a wooden one. How many
// it holds for the people who actually live there is houseCapacity: a
// stone house holds fewer people who are not one family.
func (w *World) room(h int) int {
	if b := w.buildings[h]; b.Kind == "house" && b.Level > 0 {
		return w.Rule("stone_house_family")
	}
	return w.Rule("house_beds") + 1 + w.buildings[h].made().beds
}

// sharedRoom is how many people house h holds when they are not one
// family: the stone_house_shared rule in a stone house, room() in a
// wooden one.
func (w *World) sharedRoom(h int) int {
	if b := w.buildings[h]; b.Kind == "house" && b.Level > 0 {
		return w.Rule("stone_house_shared")
	}
	return w.room(h)
}

// residentsOf lists the living people whose home is h, in villager order.
func (w *World) residentsOf(h int) []int {
	var out []int
	for i := range w.villagers {
		if v := &w.villagers[i]; !v.Dead && v.Home == h {
			out = append(out, i)
		}
	}
	return out
}

// bonded reports whether i and j are joined by a partner or a parent
// link, either way round.
func (w *World) bonded(i, j int) bool {
	a, b := &w.villagers[i], &w.villagers[j]
	return a.shift.Partner == j+1 || b.shift.Partner == i+1 ||
		slices.Contains(a.shift.Parents[:], j+1) || slices.Contains(b.shift.Parents[:], i+1)
}

// oneFamily reports whether residents are all joined into one family by
// partner and parent links, with at least one such link.
func (w *World) oneFamily(residents []int) bool {
	if len(residents) < 2 {
		return false
	}
	in := make(map[int]bool, len(residents))
	for _, r := range residents {
		in[r] = true
	}
	seen := map[int]bool{residents[0]: true}
	stack := []int{residents[0]}
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, y := range residents {
			if !seen[y] && w.bonded(x, y) {
				seen[y] = true
				stack = append(stack, y)
			}
		}
	}
	return len(seen) == len(residents)
}

// capacityFor lists residents as they would stand if group also lived
// there: the room() of one family, the sharedRoom() of anyone else.
// An empty house holds room().
func (w *World) capacityFor(h int, residents []int) int {
	if len(residents) == 0 {
		return w.room(h)
	}
	if w.oneFamily(residents) {
		return w.room(h)
	}
	return w.sharedRoom(h)
}

// houseCapacity is how many people house h holds for the people who
// live there now.
func (w *World) houseCapacity(h int) int { return w.capacityFor(h, w.residentsOf(h)) }

// fitsGroup reports whether group fits in house h beside residents,
// the people who live there now (group itself not counted).
func (w *World) fitsGroup(h int, residents, group []int) bool {
	all := make([]int, 0, len(residents)+len(group))
	all = append(all, residents...)
	all = append(all, group...)
	return len(all) <= w.capacityFor(h, all)
}

// hasOtherFamily reports whether residents hold a family of their own:
// two of them joined by a partner or a parent link.
func (w *World) hasOtherFamily(residents []int) bool {
	for x, a := range residents {
		for _, b := range residents[x+1:] {
			if w.bonded(a, b) {
				return true
			}
		}
	}
	return false
}

// homeGroups partitions the living into households for housing: a
// partner stays with their partner, and a child stays with a living
// parent while the child is small or has no partner of their own. A
// grown child with a partner starts a household of their own, and a
// grown single child stays with a living parent. Everybody else is a
// household of one.
func (w *World) homeGroups() [][]int {
	n := len(w.villagers)
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	union := func(a, b int) {
		if ra, rb := find(a), find(b); ra != rb {
			parent[ra] = rb
		}
	}
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead {
			continue
		}
		if p := v.shift.Partner - 1; p >= 0 && p < n && !w.villagers[p].Dead {
			union(i, p)
		}
		if v.IsChild || v.shift.Partner == 0 {
			for _, p := range v.shift.Parents {
				if p > 0 && p <= n && !w.villagers[p-1].Dead {
					union(i, p-1)
				}
			}
		}
	}
	byRoot := map[int][]int{}
	var roots []int
	for i := range w.villagers {
		if w.villagers[i].Dead {
			continue
		}
		r := find(i)
		if _, ok := byRoot[r]; !ok {
			roots = append(roots, r)
		}
		byRoot[r] = append(byRoot[r], i)
	}
	groups := make([][]int, 0, len(roots))
	for _, r := range roots {
		groups = append(groups, byRoot[r])
	}
	return groups
}

// groupOf returns the household of villager i.
func (w *World) groupOf(i int) []int {
	for _, g := range w.homeGroups() {
		if slices.Contains(g, i) {
			return g
		}
	}
	return []int{i}
}

// fittingHouse reports whether house h fits group beside the people
// who live there now, with no other family already in it.
func (w *World) fittingHouse(h int, group []int) bool {
	residents := w.residentsOf(h)
	others := make([]int, 0, len(residents))
	for _, r := range residents {
		if !slices.Contains(group, r) {
			others = append(others, r)
		}
	}
	return !w.hasOtherFamily(others) && w.fitsGroup(h, others, group)
}

// ownHouse is a house for the household of villager i: one that fits
// the household and holds no other family. -1 when there is none.
func (w *World) ownHouse(i int) int {
	group := w.groupOf(i)
	for h, b := range w.buildings {
		if b.Kind == "house" && usable(b) && w.fittingHouse(h, group) {
			return h
		}
	}
	return -1
}

// homelessGroups lists the households that need a house: a household
// is not housed together in a house that fits it, and no fitting
// house stands — one that fits it and holds no other family. A house
// that merely has a place free is no reason to build.
func (w *World) homelessGroups() [][]int {
	var out [][]int
	for _, group := range w.homeGroups() {
		home := w.villagers[group[0]].Home
		ok := home >= 0 && home < len(w.buildings) && w.buildings[home].Kind == "house" && usable(w.buildings[home])
		if ok {
			for _, i := range group {
				ok = ok && w.villagers[i].Home == home
			}
			residents := w.residentsOf(home)
			others := make([]int, 0, len(residents))
			for _, r := range residents {
				if !slices.Contains(group, r) {
					others = append(others, r)
				}
			}
			ok = ok && !w.hasOtherFamily(others) && len(residents) <= w.capacityFor(home, residents)
		}
		if !ok && w.ownHouse(group[0]) < 0 {
			out = append(out, group)
		}
	}
	return out
}

// homesShort reports whether the village needs another house: some
// household has no fitting house — one that fits it and holds no
// other family. A house that merely has a place free, or a full
// house that fits everybody in it, is no reason to build.
func (w *World) homesShort() bool { return len(w.homelessGroups()) > 0 }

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
		if v.Home < 0 || v.Home != w.villagers[j].Home || w.livesIn(v.Home) >= w.houseCapacity(v.Home) {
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

// pickHouse chooses a house for group among the houses already
// settled (everybody else still sleeps outside): one that fits the
// group, and, when strict, holds no family of its own. The group's
// present home wins when it is still usable; then, for a family, an
// empty house, then the emptiest; for a person without family, the
// house with the most singles already in it, so they share together.
// -1 when no house qualifies.
func (w *World) pickHouse(group []int, strict bool, present []int) int {
	samePresent := -1
	if len(group) > 0 && present[group[0]] >= 0 {
		samePresent = present[group[0]]
		for _, i := range group {
			if present[i] != samePresent {
				samePresent = -1
				break
			}
		}
	}
	best, bestScore := -1, [4]int{}
	for h, b := range w.buildings {
		if b.Kind != "house" || !usable(b) {
			continue
		}
		residents := w.residentsOf(h)
		if strict && w.hasOtherFamily(residents) {
			continue
		}
		if len(group) > 1 && w.hasOtherFamily(residents) {
			continue // a family never shares a house with another family
		}
		if !w.fitsGroup(h, residents, group) {
			continue
		}
		score := [4]int{0, 0, 0, -h}
		if h == samePresent {
			score[0] = 2
		} else if len(residents) == 0 {
			score[0] = 1
		}
		if len(group) == 1 { // pack singles together: most residents first
			score[1] = len(residents)
		} else { // a family takes the emptiest house
			score[1] = -len(residents)
		}
		if best < 0 || score[0] > bestScore[0] || score[0] == bestScore[0] && score[1] > bestScore[1] ||
			score[0] == bestScore[0] && score[1] == bestScore[1] && score[2] > bestScore[2] ||
			score[0] == bestScore[0] && score[1] == bestScore[1] && score[2] == bestScore[2] && score[3] > bestScore[3] {
			best, bestScore = h, score
		}
	}
	return best
}

// houseSplitPresent houses a new couple together in the present
// home of its housed member when the house fits the couple
// beside its present residents once as few lone residents
// (households of one) as needed give way. It returns the house
// it placed the group in, or -1; the displaced singles are set
// to sleep outside. Present homes are tried most lived-in
// first, then by house index.
func (w *World) houseSplitPresent(group, present []int, kept map[int]bool) int {
	// Only a new couple, one member housed and the other outside:
	// a larger or otherwise split household keeps the home it
	// had, as before, so this does not move every village.
	if len(group) != 2 || w.villagers[group[0]].shift.Partner != group[1]+1 {
		return -1
	}
	housed, outside := 0, 0
	for _, i := range group {
		if present[i] >= 0 {
			housed++
		} else if present[i] < 0 {
			outside++
		}
	}
	if housed != 1 || outside != 1 {
		return -1
	}
	single := make(map[int]bool, len(w.villagers))
	for _, g := range w.homeGroups() {
		if len(g) == 1 {
			single[g[0]] = true
		}
	}
	count := map[int]int{}
	for _, i := range group {
		if present[i] >= 0 {
			count[present[i]]++
		}
	}
	homes := make([]int, 0, len(count))
	for h := range count {
		homes = append(homes, h)
	}
	slices.SortStableFunc(homes, func(a, b int) int {
		if count[a] != count[b] {
			return count[b] - count[a]
		}
		return a - b
	})
	for _, h := range homes {
		if h >= len(w.buildings) || w.buildings[h].Kind != "house" || w.buildings[h].Level > 0 || !usable(w.buildings[h]) {
			continue
		}
		var others, singles []int
		for _, r := range w.residentsOf(h) {
			if single[r] && present[r] == h && kept[r] {
				singles = append(singles, r)
			} else {
				others = append(others, r)
			}
		}
		if w.hasOtherFamily(others) {
			continue // a family lives there: giving way singles cannot help
		}
		// Displace the last single first, as few as needed: the
		// earliest singles keep their bed.
		for k := 0; k <= len(singles); k++ {
			filtered := append(append([]int{}, others...), singles[:len(singles)-k]...)
			if !w.fitsGroup(h, filtered, group) {
				continue
			}
			for _, i := range group {
				w.villagers[i].Home = h
			}
			for _, d := range singles[len(singles)-k:] {
				// A displaced single takes a family-free
				// place at once when one stands, else it
				// sleeps outside until tomorrow's turn.
				if h2 := w.pickHouse([]int{d}, true, present); h2 >= 0 {
					w.villagers[d].Home = h2
				} else {
					w.villagers[d].Home = -1
				}
			}
			return h
		}
	}
	return -1
}

// assignHomes houses by household: a family — a couple with their
// children, a lone parent with theirs, a grown single child with a
// living parent — in one house, families apart from other families,
// and people without family together in houses of their own, when
// there is a place. Households are settled largest first, then the
// earliest; a household that fits nowhere sleeps outside, which is
// what makes the village want another house.
func (w *World) assignHomes() {
	present := make([]int, len(w.villagers))
	for i := range w.villagers {
		present[i] = w.villagers[i].Home
	}
	groups := w.homeGroups()
	slices.SortStableFunc(groups, func(a, b []int) int {
		switch {
		case len(a) > 1 && len(b) == 1:
			return -1
		case len(a) == 1 && len(b) > 1:
			return 1
		case len(a) != len(b):
			return len(b) - len(a)
		default:
			return a[0] - b[0]
		}
	})
	// Households that already live together in a house that fits
	// them, with no other family in it, stay where they are; only
	// the rest are housed anew.
	var kept, rest [][]int
	for _, group := range groups {
		home := present[group[0]]
		keep := home >= 0 && home < len(w.buildings) && w.buildings[home].Kind == "house" && usable(w.buildings[home])
		if keep {
			for _, i := range group {
				keep = keep && present[i] == home
			}
		}
		if keep {
			residents := w.residentsOf(home)
			others := make([]int, 0, len(residents))
			for _, r := range residents {
				if !slices.Contains(group, r) {
					others = append(others, r)
				}
			}
			keep = len(residents) <= w.capacityFor(home, residents) && !w.hasOtherFamily(others)
		}
		if keep {
			kept = append(kept, group)
		} else {
			rest = append(rest, group)
		}
	}
	for i := range w.villagers {
		if !w.villagers[i].Dead {
			w.villagers[i].Home = -1
		}
	}
	keptSet := make(map[int]bool, len(kept))
	for _, group := range kept {
		for _, i := range group {
			w.villagers[i].Home = present[i]
			keptSet[i] = true
		}
	}
	// First pass: every household takes a house that holds no other
	// family. Only when none does a household share a house with a
	// family, so a house is never packed with a second family while
	// a family-free place stands for one.
	placed := make(map[int]bool, len(rest))
	for _, group := range rest {
		if h := w.pickHouse(group, true, present); h >= 0 {
			for _, i := range group {
				w.villagers[i].Home = h
			}
			placed[group[0]] = true
		}
	}
	for _, group := range rest {
		if placed[group[0]] {
			continue
		}
		if h := w.pickHouse(group, false, present); h >= 0 {
			for _, i := range group {
				w.villagers[i].Home = h
			}
			continue
		}
		// No house fits beside the residents: a present home
		// still fits this household once the people without
		// family who lived there give way, so house the
		// household together there instead of restoring each
		// member's own present home, which would split it.
		// The displaced singles are homeless again and want
		// another house; the household itself is not evicted
		// whole, which would block its births. Only when no
		// present home fits even so does each member keep
		// the home they had.
		if w.houseSplitPresent(group, present, keptSet) >= 0 {
			continue
		}
		for _, i := range group {
			w.villagers[i].Home = present[i]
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
